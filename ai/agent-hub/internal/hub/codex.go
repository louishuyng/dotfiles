package hub

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

const codexTimeout = 15 * time.Second

// Codex is what Agent Hub needs from the Codex app server.
type Codex interface {
	Catalogue(includeSkills bool) (Catalogue, error)
	SetLibrarySkills(skills []SkillPreference) error
	SetPlugin(id string, enabled bool) error
	Close()
}

// Catalogue is what Codex itself reports as installed.
type Catalogue struct {
	Skills   []NativeSkill
	Plugins  []NativePlugin
	Warnings []string
}

type NativeSkill struct {
	Name, Path, PluginID string
	Enabled              bool
}

type NativePlugin struct {
	ID, Name, Marketplace, Version, Path string
	Enabled, remote                      bool
}

type SkillPreference struct {
	Path    string `json:"path"`
	Enabled bool   `json:"enabled"`
}

// CodexClient talks JSON-RPC to one `codex app-server` process, started on first use.
type CodexClient struct {
	Home, Executable string

	mu         sync.Mutex
	connection *codexConnection
}

type codexConnection struct {
	command *exec.Cmd

	writing sync.Mutex
	input   io.WriteCloser

	mu      sync.Mutex
	nextID  int
	pending map[int]chan codexReply
	failure error
}

type codexReply struct {
	ID     *int            `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
	failure error
}

type codexRequest struct {
	ID     int    `json:"id,omitempty"`
	Method string `json:"method"`
	Params any    `json:"params,omitempty"`
}

func (c *CodexClient) connect() (*codexConnection, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.connection != nil && c.connection.err() == nil {
		return c.connection, nil
	}
	command := exec.Command(c.Executable, "app-server", "--stdio")
	command.Dir = c.Home
	command.Env = append(os.Environ(), "CODEX_HOME="+filepath.Join(c.Home, ".codex"))
	input, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := command.Start(); err != nil {
		if isMissing(err) || errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("Codex executable was not found. Install Codex CLI or correct its executable path.")
		}
		return nil, fmt.Errorf("Codex app-server could not start (%w).", err)
	}
	connection := &codexConnection{command: command, input: input, pending: map[int]chan codexReply{}}
	go connection.read(output)
	_, err = connection.send("initialize", map[string]any{
		"clientInfo":   map[string]any{"name": "agent_hub", "version": "1.0.0"},
		"capabilities": map[string]any{"experimentalApi": true, "requestAttestation": false},
	})
	if err == nil {
		err = connection.write(codexRequest{Method: "initialized"})
	}
	if err != nil {
		connection.stop(err)
		return nil, err
	}
	c.connection = connection
	return connection, nil
}

func (c *codexConnection) read(output io.Reader) {
	lines := bufio.NewReader(output)
	for {
		line, err := lines.ReadBytes('\n')
		if err != nil {
			break
		}
		var reply codexReply
		if json.Unmarshal(line, &reply) != nil {
			c.stop(errors.New("Codex app-server returned invalid JSON."))
			break
		}
		if reply.ID != nil {
			c.deliver(*reply.ID, reply)
		}
	}
	c.command.Wait()
	c.stop(fmt.Errorf("Codex app-server exited (%d). Check Codex CLI startup and access to ~/.codex.", c.command.ProcessState.ExitCode()))
}

func (c *codexConnection) deliver(id int, reply codexReply) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if waiting, ok := c.pending[id]; ok {
		delete(c.pending, id)
		waiting <- reply
	}
}

func (c *codexConnection) err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.failure
}

// stop ends the process and fails every waiting call. Only the first reason counts.
func (c *codexConnection) stop(reason error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failure != nil {
		return
	}
	c.failure = reason
	c.input.Close()
	c.command.Process.Kill()
	for id, waiting := range c.pending {
		delete(c.pending, id)
		waiting <- codexReply{failure: reason}
	}
}

func (c *codexConnection) write(request codexRequest) error {
	line, err := json.Marshal(request)
	if err != nil {
		return err
	}
	c.writing.Lock()
	defer c.writing.Unlock()
	if _, err := c.input.Write(append(line, '\n')); err != nil {
		return errors.New("Codex app-server input closed. Refresh to reconnect.")
	}
	return nil
}

func (c *codexConnection) send(method string, params any) (json.RawMessage, error) {
	waiting := make(chan codexReply, 1)
	c.mu.Lock()
	if c.failure != nil {
		c.mu.Unlock()
		return nil, c.failure
	}
	c.nextID++
	id := c.nextID
	c.pending[id] = waiting
	c.mu.Unlock()
	if err := c.write(codexRequest{ID: id, Method: method, Params: params}); err != nil {
		c.stop(err)
	}
	select {
	case reply := <-waiting:
		if reply.failure != nil {
			return nil, reply.failure
		}
		if reply.Error != nil {
			return nil, fmt.Errorf("Codex %s failed: %s", method, reply.Error.Message)
		}
		return reply.Result, nil
	case <-time.After(codexTimeout):
		err := fmt.Errorf("Codex %s timed out after 15 seconds. Refresh to check whether the operation completed.", method)
		c.stop(err)
		return nil, err
	}
}

func (c *CodexClient) call(method string, params, result any) error {
	connection, err := c.connect()
	if err != nil {
		return err
	}
	raw, err := connection.send(method, params)
	if err != nil || result == nil {
		return err
	}
	return json.Unmarshal(raw, result)
}

// Close ends the process; the next call starts a new one that sees written settings.
func (c *CodexClient) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.connection != nil {
		c.connection.stop(errors.New("Codex app-server connection closed. Refresh to reconnect."))
		c.connection = nil
	}
}

func (c *CodexClient) readConfig() (*jsondoc.Object, error) {
	text, err := readOr(filepath.Join(c.Home, ".codex/config.toml"), "")
	if err == nil {
		var config *jsondoc.Object
		if config, err = jsondoc.ParseTOML(text); err == nil {
			return config, nil
		}
	}
	// The cause could quote a credential from the file.
	return nil, errors.New("Codex config.toml could not be read or parsed. Correct the configuration before managing skills.")
}

// SetLibrarySkills replaces the preferences of these paths and keeps all others.
func (c *CodexClient) SetLibrarySkills(skills []SkillPreference) error {
	paths := map[string]bool{}
	for _, skill := range skills {
		if !filepath.IsAbs(skill.Path) || filepath.Base(skill.Path) != "SKILL.md" {
			return errors.New("Library skills require absolute SKILL.md paths and boolean enabled states.")
		}
		if paths[skill.Path] {
			return errors.New("Library skill paths must be unique.")
		}
		paths[skill.Path] = true
	}
	defer c.Close()
	config, err := c.readConfig()
	if err != nil {
		return err
	}
	existing := config.Object("skills").Get("config")
	list, isList := existing.([]any)
	if existing != nil && !isList {
		return errors.New("Codex skills.config must be a list of skill preferences before managing library skills.")
	}
	preferences := []any{}
	for _, entry := range list {
		preference, ok := entry.(*jsondoc.Object)
		if !ok {
			return errors.New("Codex skills.config must be a list of skill preferences before managing library skills.")
		}
		if !paths[preference.String("path")] {
			preferences = append(preferences, preference)
		}
	}
	for _, skill := range skills {
		preferences = append(preferences, skill)
	}
	return c.call("config/batchWrite", map[string]any{
		"edits": []any{map[string]any{"keyPath": "skills.config", "value": preferences, "mergeStrategy": "replace"}},
	}, nil)
}

func (c *CodexClient) SetPlugin(id string, enabled bool) error {
	if !strings.Contains(id, "@") {
		return errors.New("A plugin requires its catalogue ID and boolean enabled state.")
	}
	defer c.Close()
	return c.call("config/value/write", map[string]any{
		"keyPath":       "plugins." + jsondoc.Stringify(id) + ".enabled",
		"value":         enabled,
		"mergeStrategy": "upsert",
	}, nil)
}
