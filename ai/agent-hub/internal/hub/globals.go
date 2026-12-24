package hub

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dotfiles/agent-hub/internal/jsondoc"
)

// ConfigureGlobals applies every repository-owned setting to the native files.
func (c *Config) ConfigureGlobals() error {
	if _, err := c.Inventory(); err != nil {
		return err
	}
	for _, id := range slices.Clone(c.documentOrder) {
		doc := c.documents[id]
		if doc.source == "" {
			continue
		}
		content, err := c.ReadDocument(id)
		if err != nil {
			return err
		}
		switch {
		case doc.Kind == "instruction", doc.Kind == "hook" && doc.section == "":
			err = c.linkGlobal(doc)
		case doc.toggleOnly:
			err = c.applyCodexPlugins(doc, content.Content)
		default:
			err = c.applySection(doc, content)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// linkGlobal points a native file at its repository source and keeps the file it displaces.
func (c *Config) linkGlobal(doc *Document) error {
	info, err := os.Lstat(doc.Path)
	present := err == nil
	if present && info.Mode()&os.ModeSymlink != 0 && realOr(doc.Path, "") == doc.source {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(doc.Path), 0o755); err != nil {
		return err
	}
	previous := filepath.Join(c.Data, "original-global-files", strings.Replace(doc.ID, ":", "-", 1)+"-"+newID())
	if present {
		if err := os.MkdirAll(filepath.Dir(previous), 0o700); err != nil {
			return err
		}
		if err := os.Rename(doc.Path, previous); err != nil {
			return err
		}
	}
	err = os.Symlink(doc.source, doc.Path)
	if err != nil && present {
		return errors.Join(err, os.Rename(previous, doc.Path))
	}
	return err
}

func (c *Config) applyCodexPlugins(doc *Document, wanted string) error {
	_, target, err := c.resolveDocument(doc.ID)
	if err != nil {
		return err
	}
	raw, err := readOr(target, "")
	if err != nil {
		return err
	}
	settings, err := jsondoc.ParseTOML(raw)
	if err != nil {
		return err
	}
	plugins, err := jsondoc.ParseObject(wanted)
	if err != nil {
		return err
	}
	current := settings.Object("plugins")
	for _, id := range plugins.Keys() {
		enabled, isSet := plugins.Object(id).Get("enabled").(bool)
		if !isSet || current.Object(id).Get("enabled") == enabled {
			continue
		}
		if _, err := c.backup(target, doc.ID); err != nil {
			return err
		}
		if err := c.codex.SetPlugin(id, enabled); err != nil {
			return err
		}
	}
	return nil
}

func (c *Config) applySection(doc *Document, content Content) error {
	_, target, err := c.resolveDocument(doc.ID)
	if err != nil {
		return err
	}
	settings, err := readObject(target)
	if err != nil {
		return err
	}
	wanted, err := jsondoc.Parse(content.Content)
	if err != nil {
		return err
	}
	if settings.Has(doc.section) && jsondoc.Stringify(settings.Get(doc.section)) == jsondoc.Stringify(wanted) {
		return nil
	}
	_, err = c.SaveDocument(doc.ID, content.Content, content.Revision)
	return err
}

func (c *Config) TogglePlugin(tool, id string, enabled bool) error {
	state, err := c.Inventory()
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(state.Plugins, func(p Plugin) bool { return p.Tool == tool && p.ID == id && p.Manageable }) {
		return errors.New("Manage this plugin in its native tool.")
	}
	switch tool {
	case "codex":
		err = c.toggleCodexPlugin(id, enabled)
	case "claude":
		err = c.toggleClaudePlugin(id, enabled)
	case "opencode":
		err = c.toggleOpenCodePlugin(id, enabled)
	}
	if err != nil {
		return err
	}
	c.forgetNative()
	return nil
}

func (c *Config) toggleCodexPlugin(id string, enabled bool) error {
	_, target, err := c.resolveDocument("native:codex")
	if err != nil {
		return err
	}
	if _, err := c.backup(target, "native:codex"); err != nil {
		return err
	}
	if err := c.codex.SetPlugin(id, enabled); err != nil {
		return err
	}
	return c.captureSource("native:codex")
}

func (c *Config) toggleClaudePlugin(id string, enabled bool) error {
	_, target, err := c.resolveDocument("native:claude")
	if err != nil {
		return err
	}
	raw, err := readOr(target, "{}")
	if err != nil {
		return err
	}
	next, err := jsondoc.Edit(raw, []string{"enabledPlugins", id}, enabled)
	if err != nil {
		return err
	}
	if _, err := c.backup(target, "native:claude"); err != nil {
		return err
	}
	if err := c.write(target, next); err != nil {
		return err
	}
	return c.captureSource("native:claude")
}

// toggleOpenCodePlugin removes or restores a registration; OpenCode has no enabled flag.
func (c *Config) toggleOpenCodePlugin(id string, enabled bool) error {
	current, err := c.ReadDocument("plugins:opencode")
	if err != nil {
		return err
	}
	value, err := jsondoc.Parse(current.Content)
	if err != nil {
		return err
	}
	state, err := c.readState()
	if err != nil {
		return err
	}
	entries, _ := value.([]any)
	disabled := state.Object("disabledOpenCode")
	if disabled == nil {
		disabled = jsondoc.NewObject()
	}
	at := slices.IndexFunc(entries, func(entry any) bool { return packageOf(entry) == id })
	if !enabled && at >= 0 {
		disabled.Set(id, entries[at])
		entries = slices.Delete(entries, at, at+1)
	}
	if enabled && at < 0 {
		if !disabled.Has(id) {
			return errors.New("Original plugin registration is missing.")
		}
		entries = append(entries, disabled.Get(id))
		disabled.Delete(id)
	}
	if _, err := c.SaveDocument("plugins:opencode", jsondoc.Pretty(entries), current.Revision); err != nil {
		return err
	}
	// Saving the document added a backup to the state file.
	if state, err = c.readState(); err != nil {
		return err
	}
	state.Set("disabledOpenCode", disabled)
	return c.saveState(state)
}
