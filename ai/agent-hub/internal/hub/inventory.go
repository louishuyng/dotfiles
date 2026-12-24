package hub

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

// Plugin is a native plugin of Codex, Claude or OpenCode.
type Plugin struct {
	ID         string `json:"id"`
	Tool       string `json:"tool"`
	Name       string `json:"name"`
	Enabled    bool   `json:"enabled"`
	Version    string `json:"version,omitempty"`
	Path       string `json:"path,omitempty"`
	Manageable bool   `json:"manageable"`
	Note       string `json:"note,omitempty"`
}

type Hook struct {
	Tool        string `json:"tool"`
	Event       string `json:"event"`
	Count       int    `json:"count"`
	DocumentID  string `json:"documentId"`
	Description string `json:"description"`
}

// State is everything the page shows about configuration.
type State struct {
	Library     Library    `json:"library"`
	Tools       []Tool     `json:"tools"`
	Skills      []Skill    `json:"skills"`
	Plugins     []Plugin   `json:"plugins"`
	Documents   []Document `json:"documents"`
	Hooks       []Hook     `json:"hooks"`
	Warnings    []string   `json:"warnings"`
	RefreshedAt string     `json:"refreshedAt"`
	Sync        SyncState  `json:"sync"`
	Backups     []any      `json:"backups"`
}

type SyncState struct {
	Managed    any      `json:"managed"`
	Targets    []any    `json:"targets"`
	Checks     []Check  `json:"checks"`
	Warnings   []string `json:"warnings"`
	VerifiedAt string   `json:"verifiedAt"`
}

func (c *Config) Inventory() (State, error) {
	saved, err := c.readState()
	if err != nil {
		return State{}, err
	}
	library, err := c.library()
	if err != nil {
		return State{}, err
	}
	native := c.plugins()
	tools := listTools(c.Home)
	documents := c.listDocuments(saved, library, tools)
	plugins, sources, err := c.listPlugins(saved, native)
	if err != nil {
		return State{}, err
	}
	documents = append(documents, sources...)
	hooks, warnings := c.listHooks(documents, plugins)
	checks, err := c.syncChecks(saved, library)
	if err != nil {
		return State{}, err
	}
	now := isoTime(time.Now())
	state := State{
		Library:     library,
		Tools:       tools,
		Skills:      library.Skills,
		Plugins:     plugins,
		Documents:   make([]Document, len(documents)),
		Hooks:       hooks,
		Warnings:    append(append([]string{}, native.Warnings...), warnings...),
		RefreshedAt: now,
		Sync: SyncState{
			Managed:    int64(0),
			Targets:    saved.Object("sync").Array("targets"),
			Checks:     checks,
			Warnings:   []string{"Verification covers global skills. Existing sessions must restart; project-level skill sources can add skills."},
			VerifiedAt: now,
		},
		Backups: saved.Array("backups"),
	}
	if count := saved.Object("sync").Get("count"); count != nil {
		state.Sync.Managed = count
	}
	for i, doc := range documents {
		state.Documents[i] = *doc
		state.Documents[i].Path = doc.location()
		state.Documents[i].Editable = doc.Editable && !doc.toggleOnly
	}
	return state, nil
}

func (c *Config) listDocuments(saved *jsondoc.Object, library Library, tools []Tool) []*Document {
	var docs []*Document
	add := func(d Document) { docs = append(docs, c.register(d)) }
	instructions := func(tool, path string) {
		add(Document{ID: "instructions:" + tool, Name: "Global instructions", Tool: tool, Path: c.home(path), Kind: "instruction"})
	}
	settings := func(id, name, tool, path, section string) {
		add(Document{ID: "native:" + id, Name: name, Tool: tool, Path: c.home(path), Kind: "config", section: section, format: "json"})
	}
	const (
		claudeSettings = ".claude/settings.json"
		openCode       = ".config/opencode/opencode.jsonc"
		piSettings     = ".pi/agent/settings.json"
	)
	instructions("codex", ".codex/AGENTS.md")
	instructions("claude", ".claude/CLAUDE.md")
	instructions("opencode", ".config/opencode/AGENTS.md")
	add(c.hookFile("codex"))
	add(c.hookFile("claude"))
	add(Document{ID: "plugins:opencode", Name: "OpenCode plugin registrations", Tool: "opencode", Path: c.home(openCode), Kind: "plugin", section: "plugins", format: "json"})
	settings("opencode-skills", "OpenCode additional skill roots", "opencode", openCode, "skills")
	add(Document{ID: "native:codex", Name: "Codex plugin settings", Tool: "codex", Path: c.home(".codex/config.toml"), Kind: "config", section: "plugins", toml: true, format: "json", toggleOnly: true})
	settings("pi", "Pi skill discovery", "pi", piSettings, "skills")
	settings("pi-extensions", "Pi shared hook extension", "pi", piSettings, "extensions")
	settings("pi-packages", "Pi package registrations", "pi", piSettings, "packages")
	settings("omp-plugins", "OMP plugin dependencies", "omp", ".omp/plugins/package.json", "dependencies")
	settings("claude", "Claude plugin settings", "claude", claudeSettings, "enabledPlugins")

	configured := func(id string) bool {
		return slices.ContainsFunc(tools, func(t Tool) bool { return t.ID == id && t.Configured })
	}
	for _, optional := range []struct{ tool, instructions string }{
		{"gemini", ".gemini/GEMINI.md"},
		// Cursor has no verified global AGENTS.md; use the instructions of a selected project.
		{"cursor", ""},
		{"pi", ".pi/agent/AGENTS.md"},
		{"grok-build", ".grok/AGENTS.md"},
		{"copilot", ".copilot/copilot-instructions.md"},
		{"droid", ".factory/AGENTS.md"},
	} {
		if !configured(optional.tool) {
			continue
		}
		if optional.instructions != "" {
			instructions(optional.tool, optional.instructions)
		}
		if hookFiles[optional.tool].path != "" {
			add(c.hookFile(optional.tool))
		}
	}
	for _, value := range saved.Array("projects") {
		project, _ := value.(string)
		for _, file := range []struct{ name, path, tool string }{
			{"AGENTS.md", "AGENTS.md", "shared"},
			{"CLAUDE.md", "CLAUDE.md", "claude"},
			{"GEMINI.md", "GEMINI.md", "gemini"},
			{"Copilot instructions", ".github/copilot-instructions.md", "copilot"},
		} {
			add(Document{
				ID:      "project:" + hash(project)[:12] + ":" + file.tool,
				Name:    filepath.Base(project) + " · " + file.name,
				Tool:    file.tool,
				Path:    filepath.Join(project, file.path),
				Kind:    "instruction",
				project: project,
			})
		}
	}
	c.register(Document{ID: "library:manifest", Name: "Library manifest", Tool: "shared", Path: filepath.Join(library.Path, "manifest.json"), Kind: "config", format: "json"})
	for _, skill := range library.Skills {
		add(Document{ID: skill.DocumentID, Name: skill.Name, Tool: "shared", Path: skill.Path, Kind: "skill", format: "skill"})
	}
	return docs
}

// hookFiles maps an agent to its hook file, and to the section when other settings share it.
var hookFiles = map[string]struct{ path, section string }{
	"codex":      {".codex/hooks.json", ""},
	"claude":     {".claude/settings.json", "hooks"},
	"gemini":     {".gemini/settings.json", "hooks"},
	"cursor":     {".cursor/hooks.json", ""},
	"grok-build": {".grok/hooks/agent-hub.json", "hooks"},
}

func (c *Config) hookFile(tool string) Document {
	name := map[string]string{"codex": "Codex lifecycle hooks", "claude": "Claude lifecycle hooks"}[tool]
	if name == "" {
		name = "Lifecycle hooks"
	}
	file := hookFiles[tool]
	return Document{ID: "hooks:" + tool, Name: name, Tool: tool, Path: c.home(file.path), Kind: "hook", section: file.section, format: "json"}
}

// installedPlugin picks the user-wide entry of a Claude plugin that has one entry per scope.
func installedPlugin(value any) (entry *jsondoc.Object, userScope bool) {
	list, isList := value.([]any)
	if !isList {
		entry, _ = value.(*jsondoc.Object)
		return entry, false
	}
	for _, item := range list {
		if object, _ := item.(*jsondoc.Object); object.String("scope") == "user" {
			return object, true
		}
	}
	if len(list) > 0 {
		entry, _ = list[0].(*jsondoc.Object)
	}
	return entry, false
}

func (c *Config) claudePlugins() (*jsondoc.Object, error) {
	registry, err := readObject(c.home(".claude/plugins/installed_plugins.json"))
	return registry.Object("plugins"), err
}

// packageOf reads an OpenCode or Pi registration, which is a string or an object.
func packageOf(value any) string {
	if name, ok := value.(string); ok {
		return name
	}
	object, _ := value.(*jsondoc.Object)
	return object.String("package")
}

// listPlugins also returns the source files of plugins that live in this repository.
func (c *Config) listPlugins(saved *jsondoc.Object, native Catalogue) ([]Plugin, []*Document, error) {
	plugins := []Plugin{}
	for _, p := range native.Plugins {
		plugins = append(plugins, Plugin{ID: p.ID, Tool: "codex", Name: p.Name, Enabled: p.Enabled, Version: p.Version, Path: p.Path, Manageable: true})
	}
	settings, err := readObject(c.home(".claude/settings.json"))
	if err != nil {
		return nil, nil, err
	}
	claude, err := c.claudePlugins()
	if err != nil {
		return nil, nil, err
	}
	for id, value := range claude.All() {
		entry, userScope := installedPlugin(value)
		name, _, _ := strings.Cut(id, "@")
		plugins = append(plugins, Plugin{
			ID:         id,
			Tool:       "claude",
			Name:       name,
			Enabled:    !settings.Object("enabledPlugins").IsFalse(id),
			Version:    entry.String("version"),
			Path:       entry.String("installPath"),
			Manageable: userScope,
			Note:       "Restart Claude Code after changing plugin state.",
		})
	}
	openCode, err := readObject(c.home(".config/opencode/opencode.jsonc"))
	if err != nil {
		return nil, nil, err
	}
	var sources []*Document
	for _, value := range openCode.Array("plugins") {
		id := packageOf(value)
		plugins = append(plugins, Plugin{ID: id, Tool: "opencode", Name: filepath.Base(id), Path: id, Enabled: true, Manageable: true, Note: "Restart OpenCode to reload plugin registrations."})
		sources = append(sources, c.pluginSources(id)...)
	}
	for _, id := range saved.Object("disabledOpenCode").Keys() {
		plugins = append(plugins, Plugin{ID: id, Tool: "opencode", Name: filepath.Base(id), Path: id, Manageable: true})
	}
	return plugins, sources, nil
}

func (c *Config) pluginSources(path string) []*Document {
	if !filepath.IsAbs(path) || !insideAny([]string{c.ai("opencode/plugins"), c.ai("plugins")}, filepath.Clean(path)) {
		return nil
	}
	folder, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil
	}
	var docs []*Document
	for _, name := range []string{"index.ts", "index.js", "index.mjs", "src/index.ts"} {
		file := filepath.Join(folder, name)
		if exists(file) {
			docs = append(docs, c.register(Document{ID: "source:" + hash(file)[:12], Name: filepath.Base(folder) + " · " + name, Tool: "opencode", Path: file, Kind: "hook-source", format: "source"}))
		}
	}
	return docs
}

func (c *Config) listHooks(documents []*Document, plugins []Plugin) (hooks []Hook, warnings []string) {
	hooks = []Hook{}
	for _, doc := range documents {
		if doc.Kind != "hook" {
			continue
		}
		content, err := c.ReadDocument(doc.ID)
		if err != nil {
			warnings = append(warnings, doc.Tool+" hooks: "+err.Error())
			continue
		}
		value, err := jsondoc.ParseObject(content.Content)
		if err != nil {
			warnings = append(warnings, doc.Tool+" hooks: "+err.Error())
			continue
		}
		for event, entries := range hookEvents(value).All() {
			if list, ok := entries.([]any); ok {
				hooks = append(hooks, Hook{doc.Tool, event, countActions(list), doc.ID, "Configured lifecycle actions"})
			}
		}
	}
	for _, plugin := range plugins {
		if plugin.Tool == "opencode" && plugin.Enabled {
			hooks = append(hooks, Hook{"opencode", plugin.Name, 1, "plugins:opencode", "Native v2 plugin lifecycle hooks"})
		}
	}
	return hooks, warnings
}

func countActions(entries []any) int {
	count := 0
	for _, entry := range entries {
		object, _ := entry.(*jsondoc.Object)
		if actions, ok := object.Get("hooks").([]any); ok {
			count += len(actions)
		} else {
			count++
		}
	}
	return count
}

func fileNames(directory string) []string {
	entries, _ := os.ReadDir(directory)
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}
