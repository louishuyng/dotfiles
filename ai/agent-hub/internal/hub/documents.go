package hub

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"dotfiles/agent-hub/internal/jsondoc"
)

var (
	backupID      = regexp.MustCompile(`^[\da-f-]{36}$`)
	privateFolder = regexp.MustCompile(`/(?:\.ssh|\.aws|\.codex|\.claude|Library)(?:/|$)`)
	listSections  = []string{"plugins", "skills", "extensions", "packages"}
)

// Document is one file, or one section of a native settings file, that the page can edit.
type Document struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Tool     string `json:"tool"`
	Path     string `json:"path"`
	Kind     string `json:"kind"`
	Exists   bool   `json:"exists"`
	Editable bool   `json:"editable"`

	// source is the repository copy of a global setting, empty when there is none.
	source  string
	project string
	// section names the only part of a private settings file that may leave it.
	section    string
	toml       bool
	format     string
	toggleOnly bool
}

// Content is a document as the editor receives it.
type Content struct {
	ID       string `json:"id"`
	Content  string `json:"content"`
	Revision string `json:"revision"`
	Path     string `json:"path"`
	Editable bool   `json:"editable"`
}

// register adds or refreshes a document and derives its repository copy.
func (c *Config) register(d Document) *Document {
	switch {
	case d.Kind == "instruction" && d.project == "":
		d.source = c.ai("AGENTS.md")
	case d.Kind == "hook":
		d.source = c.ai("hooks/" + d.Tool + ".json")
	case d.Kind == "config" && strings.HasPrefix(d.ID, "native:"), d.ID == "plugins:opencode":
		d.source = c.ai("config/" + strings.Replace(d.ID, ":", "-", 1) + ".json")
	}
	d.Editable = true
	d.Exists = exists(d.location())
	if c.documents[d.ID] == nil {
		c.documentOrder = append(c.documentOrder, d.ID)
	}
	c.documents[d.ID] = &d
	return &d
}

func (d *Document) location() string {
	if d.source != "" {
		return d.source
	}
	return d.Path
}

func (c *Config) resolveDocument(id string) (*Document, string, error) {
	doc := c.documents[id]
	if doc == nil {
		return nil, "", errors.New("Unknown document. Refresh the inventory first.")
	}
	target, err := resolve(doc.Path)
	if err != nil {
		return nil, "", err
	}
	if doc.source != "" {
		if real, err := resolve(doc.source); err != nil || real != doc.source {
			return nil, "", errors.New("Global configuration sources must be real files inside dotfiles/ai.")
		}
	}
	if doc.project != "" {
		project, err := filepath.EvalSymlinks(doc.project)
		if err != nil {
			return nil, "", err
		}
		if !inside(project, target) {
			return nil, "", errors.New("This project file links outside the selected project. Edit its source directly.")
		}
		return doc, target, nil
	}
	allowed := []string{c.Root}
	for _, relative := range []string{".codex", ".claude", ".config/opencode", ".gemini", ".cursor", ".pi/agent", ".omp/plugins", ".grok", ".copilot", ".factory"} {
		allowed = append(allowed, c.home(relative))
	}
	if !insideAny(allowed, target) {
		return nil, "", errors.New("The symlink target is outside managed configuration roots.")
	}
	return doc, target, nil
}

// projected returns the part of a native file that the page may see.
func (d *Document) projected(raw string) (string, error) {
	if d.section == "" {
		if raw == "" && d.Kind == "hook" {
			empty := jsondoc.NewObject()
			if d.Tool == "cursor" {
				empty.Set("version", int64(1))
			}
			empty.Set("hooks", jsondoc.NewObject())
			return jsondoc.Pretty(empty) + "\n", nil
		}
		return raw, nil
	}
	settings, err := d.parse(raw)
	if err != nil {
		return "", err
	}
	value := settings.Get(d.section)
	if value == nil {
		value = jsondoc.NewObject()
		if slices.Contains(listSections, d.section) && !d.toml {
			value = []any{}
		}
	}
	return jsondoc.Pretty(value), nil
}

func (d *Document) parse(raw string) (*jsondoc.Object, error) {
	if d.toml {
		return jsondoc.ParseTOML(raw)
	}
	return jsondoc.ParseObject(orElse(&raw, "{}"))
}

func (c *Config) ReadDocument(id string) (Content, error) {
	doc, target, err := c.resolveDocument(id)
	if err != nil {
		return Content{}, err
	}
	raw, err := readOr(target, "")
	if err != nil {
		return Content{}, err
	}
	if len(raw) > maxDocument {
		return Content{}, errors.New("Document exceeds the 2 MB editing limit.")
	}
	content, err := doc.projected(raw)
	if err != nil {
		// The parser's own message could quote a credential.
		return Content{}, errors.New("Configuration syntax is invalid. Repair it in the native tool before editing.")
	}
	result := Content{ID: id, Path: target, Editable: doc.Editable && !doc.toggleOnly}
	if doc.source == "" {
		result.Content = content
		result.Revision = hash(raw)
		return result, nil
	}
	if !exists(doc.source) {
		if err := c.write(doc.source, content); err != nil {
			return Content{}, err
		}
	}
	source, err := os.ReadFile(doc.source)
	if err != nil {
		return Content{}, err
	}
	result.Path = doc.source
	result.Content = string(source)
	result.Revision = hash(raw + result.Content)
	return result, nil
}

// current reads a document's native file and rejects an edit based on an older revision.
func (c *Config) current(doc *Document, target, revision, stale string) (string, error) {
	raw, err := readOr(target, "")
	if err != nil {
		return "", err
	}
	source := ""
	if doc.source != "" {
		if source, err = readOr(doc.source, ""); err != nil {
			return "", err
		}
	}
	if hash(raw+source) != revision {
		return "", errors.New(stale)
	}
	return raw, nil
}

func (c *Config) SaveDocument(id, content, revision string) (Content, error) {
	doc, target, err := c.resolveDocument(id)
	if err != nil {
		return Content{}, err
	}
	if !doc.Editable {
		return Content{}, errors.New("This managed plugin content is read-only.")
	}
	if err := doc.validate(content); err != nil {
		return Content{}, err
	}
	raw, err := c.current(doc, target, revision, "This file changed outside Agent Hub. Reload it before saving.")
	if err != nil {
		return Content{}, err
	}
	if doc.toggleOnly || doc.toml {
		return Content{}, errors.New("Manage Codex enablement using its native toggles.")
	}
	next := content
	if doc.section != "" {
		value, err := jsondoc.Parse(content)
		if err != nil {
			return Content{}, err
		}
		if next, err = jsondoc.Edit(orElse(&raw, "{}"), []string{doc.section}, value); err != nil {
			return Content{}, err
		}
	}
	if _, err := c.backup(target, id); err != nil {
		return Content{}, err
	}
	if err := c.write(target, next); err != nil {
		return Content{}, err
	}
	if doc.source != "" && doc.source != target {
		if err := c.write(doc.source, content); err != nil {
			return Content{}, errors.Join(err, c.write(target, raw))
		}
	}
	c.forgetNative()
	return c.ReadDocument(id)
}

func (c *Config) Restore(id, revision string) (Content, error) {
	if !backupID.MatchString(id) {
		return Content{}, errors.New("Unknown backup.")
	}
	saved, err := os.ReadFile(c.backupFile(id))
	if err != nil {
		return Content{}, err
	}
	backup, err := jsondoc.ParseObject(string(saved))
	if err != nil {
		return Content{}, err
	}
	documentID := backup.String("documentId")
	doc, target, err := c.resolveDocument(documentID)
	if err != nil {
		return Content{}, err
	}
	if target != backup.String("path") || !doc.Editable {
		return Content{}, errors.New("The backup belongs to a different file target.")
	}
	if _, err := c.current(doc, target, revision, "Reload the current file before restoring its backup."); err != nil {
		return Content{}, err
	}
	if _, err := c.backup(target, documentID); err != nil {
		return Content{}, err
	}
	if backup.IsTrue("existed") {
		err = c.write(target, backup.String("content"))
	} else {
		err = removeFile(target)
	}
	if err != nil {
		return Content{}, err
	}
	if err := c.captureSource(documentID); err != nil {
		return Content{}, err
	}
	c.forgetNative()
	return c.ReadDocument(documentID)
}

// captureSource copies a native setting back into the repository.
func (c *Config) captureSource(id string) error {
	doc, target, err := c.resolveDocument(id)
	if err != nil || doc.source == "" || doc.source == target {
		return err
	}
	content, err := readOr(target, "")
	if err != nil {
		return err
	}
	if doc.section != "" {
		if content, err = doc.projected(content); err != nil {
			return errors.New("Native configuration syntax is invalid. Repair it before exporting settings.")
		}
	}
	return c.write(doc.source, content)
}
