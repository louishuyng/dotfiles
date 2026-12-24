package agenthub

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// fakes puts commands on PATH that this test answers.
func (w *world) fakes(names ...string) {
	w.t.Helper()
	program, err := os.Executable()
	w.must(err)
	for _, name := range names {
		w.must(os.Symlink(program, filepath.Join(w.base, "bin", name)))
	}
}

// answer sets what a command prints: "NAME ARG", or "NAME" for every call.
func (w *world) answer(call, output string) { w.put(filepath.Join(w.base, "fakes", call), output) }

func fake(folder, name string, arguments []string) int {
	if name == "codex" && len(arguments) > 0 && arguments[0] == "app-server" {
		return fakeCodex(folder)
	}
	appendLine(folder+"/calls", name+" "+strings.Join(arguments, " "))
	for _, key := range []string{name + " " + strings.Join(arguments, " "), name + " " + strings.Join(arguments[:min(1, len(arguments))], ""), name} {
		key = strings.ReplaceAll(key, "/", "_")
		if message, err := os.ReadFile(folder + "/fail " + key); err == nil {
			fmt.Fprint(os.Stderr, string(message))
			return 3
		}
		if answer, err := os.ReadFile(folder + "/" + key); err == nil {
			fmt.Print(string(answer))
			return 0
		}
	}
	return 0
}

func appendLine(path, line string) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	fmt.Fprintln(file, line)
}

type codexSkill struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Enabled  bool   `json:"enabled"`
	PluginID string `json:"pluginId,omitempty"`
}

// codexScript is what a test leaves in fakes/codex.json to change the answers of the fake.
type codexScript struct {
	// Replies maps a method to its whole result, Errors to an error message.
	Replies map[string]json.RawMessage `json:"replies"`
	Errors  map[string]string          `json:"errors"`
	Extra   []codexSkill               `json:"extra"`
	// Remote skills stay hidden until their plugin is read.
	Remote []codexSkill `json:"remote"`
	Exit   bool         `json:"exit"`
	Raw    string       `json:"raw"`
}

type codexCall struct {
	ID     int             `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

// fakeCodex answers like `codex app-server`: replies can arrive out of order, and skill
// preferences survive a restart.
func fakeCodex(folder string) int {
	if readScript(folder).Exit {
		return 4
	}
	var output sync.Mutex
	loaded := map[string]bool{}
	lines := bufio.NewScanner(os.Stdin)
	lines.Buffer(nil, 16<<20)
	for lines.Scan() {
		var call codexCall
		if err := json.Unmarshal(lines.Bytes(), &call); err != nil {
			panic(err)
		}
		appendLine(folder+"/codex.log", call.Method+" "+sorted(call.Params))
		if call.ID == 0 {
			continue
		}
		script := readScript(folder)
		reply := codexReply(folder, script, call, loaded)
		if script.Raw != "" {
			reply = script.Raw
		}
		go func() {
			time.Sleep(time.Duration(call.ID%2) * 10 * time.Millisecond)
			output.Lock()
			defer output.Unlock()
			fmt.Println(reply)
		}()
	}
	return 0
}

func readScript(folder string) codexScript {
	var script codexScript
	content, err := os.ReadFile(folder + "/codex.json")
	if err == nil && json.Unmarshal(content, &script) != nil {
		panic("codex.json is not valid")
	}
	return script
}

func sorted(raw json.RawMessage) string {
	var value any
	json.Unmarshal(raw, &value)
	return encode(value)
}

func codexReply(folder string, script codexScript, call codexCall, loaded map[string]bool) string {
	if message := script.Errors[call.Method]; message != "" {
		return fmt.Sprintf(`{"id":%d,"error":{"code":-32601,"message":%s}}`, call.ID, encode(message))
	}
	result := "{}"
	switch call.Method {
	case "plugin/read":
		var parameters struct{ PluginName string }
		json.Unmarshal(call.Params, &parameters)
		loaded[parameters.PluginName] = true
	case "config/batchWrite":
		os.WriteFile(folder+"/codex-preferences.json", call.Params, 0o600)
	case "skills/list":
		result = `{"data":[{"skills":` + encode(codexSkills(folder, script, loaded)) + `,"errors":[]}]}`
	}
	if fixed := script.Replies[call.Method]; fixed != nil {
		result = string(fixed)
	}
	return fmt.Sprintf(`{"id":%d,"result":%s}`, call.ID, strings.ReplaceAll(result, "\n", ""))
}

// codexSkills lists the shared library and the scripted extras with the saved preferences.
func codexSkills(folder string, script codexScript, loaded map[string]bool) []codexSkill {
	skills := []codexSkill{}
	files, _ := filepath.Glob(filepath.Join(os.Getenv("HOME"), ".dotfiles/ai/skills/*/SKILL.md"))
	slices.Sort(files)
	for _, file := range files {
		skills = append(skills, codexSkill{Name: filepath.Base(filepath.Dir(file)), Path: file, Enabled: true})
	}
	skills = append(skills, script.Extra...)
	for _, skill := range script.Remote {
		name, _, _ := strings.Cut(skill.PluginID, "@")
		if loaded[name] {
			skills = append(skills, skill)
		}
	}
	for _, preference := range savedPreferences(folder) {
		for i := range skills {
			if skills[i].Path == preference.Path {
				skills[i].Enabled = preference.Enabled
			}
		}
	}
	return skills
}

func savedPreferences(folder string) []codexSkill {
	var saved struct {
		Edits []struct{ Value []codexSkill }
	}
	content, err := os.ReadFile(folder + "/codex-preferences.json")
	if err != nil || json.Unmarshal(content, &saved) != nil || len(saved.Edits) == 0 {
		return nil
	}
	return saved.Edits[0].Value
}

func (w *world) codex(script codexScript) {
	w.t.Helper()
	w.answer("codex.json", encode(script))
}
