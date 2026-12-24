package hub

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

const cacheTime = time.Minute

// Config owns the native settings, the shared skill library and the private state file. It is
// not safe for concurrent use: the server guards it with one lock.
type Config struct {
	Home, Root, Data string

	codex Codex
	// write and targets are replaced in tests.
	write   func(path, content string) error
	targets func() []syncTarget

	documents     map[string]*Document
	documentOrder []string
	catalogue     Catalogue
	catalogueTime time.Time
	audit         *skillAudit
	auditTime     time.Time
	plan          *syncPlan
}

// NewConfig creates the private data folder and resolves every root to its real path.
func NewConfig(home, root, data string, codex Codex) (*Config, error) {
	if err := os.MkdirAll(filepath.Join(data, "backups"), 0o700); err != nil {
		return nil, err
	}
	c := &Config{codex: codex, write: writeAtomic, documents: map[string]*Document{}}
	c.targets = c.syncTargets
	for _, path := range []struct {
		field *string
		value string
	}{{&c.Home, home}, {&c.Root, root}, {&c.Data, data}} {
		absolute, err := filepath.Abs(path.value)
		if err != nil {
			return nil, err
		}
		if *path.field, err = filepath.EvalSymlinks(absolute); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (c *Config) home(relative string) string { return filepath.Join(c.Home, relative) }
func (c *Config) ai(relative string) string   { return filepath.Join(c.Root, "ai", relative) }

func (c *Config) stateFile() string { return filepath.Join(c.Data, "state.json") }

func (c *Config) readState() (*jsondoc.Object, error) { return readObject(c.stateFile()) }

func (c *Config) saveState(state *jsondoc.Object) error {
	return c.write(c.stateFile(), jsondoc.Pretty(state))
}

// readObject reads JSONC and treats a missing or empty file as an empty object.
func readObject(path string) (*jsondoc.Object, error) {
	text, err := readOr(path, "{}")
	if err != nil {
		return nil, err
	}
	return jsondoc.ParseObject(text)
}

func (c *Config) forgetNative() {
	c.catalogueTime = time.Time{}
	c.auditTime = time.Time{}
}

func (c *Config) plugins() Catalogue {
	if time.Since(c.catalogueTime) < cacheTime {
		return c.catalogue
	}
	catalogue, err := c.codex.Catalogue(false)
	if err != nil {
		catalogue = Catalogue{Warnings: []string{err.Error()}}
	}
	c.catalogue = catalogue
	c.catalogueTime = time.Now()
	return catalogue
}

// backup stores the current content privately and lists it in the state file.
func (c *Config) backup(path, documentID string) (string, error) {
	content, err := readOptional(path)
	if err != nil {
		return "", err
	}
	id := newID()
	record := jsondoc.NewObject("path", path, "content", orElse(content, ""), "existed", content != nil, "documentId", documentID)
	if err := os.WriteFile(c.backupFile(id), []byte(jsondoc.Stringify(record)), 0o600); err != nil {
		return "", err
	}
	state, err := c.readState()
	if err != nil {
		return "", err
	}
	entry := jsondoc.NewObject("id", id, "name", filepath.Base(path), "createdAt", isoTime(time.Now()), "documentId", documentID)
	state.Set("backups", append([]any{entry}, state.Array("backups")...))
	return id, c.saveState(state)
}

func (c *Config) backupFile(id string) string {
	return filepath.Join(c.Data, "backups", id+".json")
}

// SelectProject adds the instruction files of one project to the editable documents.
func (c *Config) SelectProject(selected string) error {
	if !filepath.IsAbs(selected) {
		return errors.New("Enter an absolute local project directory.")
	}
	project, err := filepath.EvalSymlinks(selected)
	if err != nil {
		return err
	}
	info, err := os.Stat(project)
	if err != nil {
		return err
	}
	if !info.IsDir() || !inside(c.Home, project) || privateFolder.MatchString(project) {
		return errors.New("Choose a project directory inside your home folder.")
	}
	state, err := c.readState()
	if err != nil {
		return err
	}
	projects := state.Array("projects")
	for _, known := range projects {
		if known == project {
			return nil
		}
	}
	state.Set("projects", append(projects, project))
	return c.saveState(state)
}
