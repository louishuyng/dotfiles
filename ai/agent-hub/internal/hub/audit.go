package hub

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

// Check compares one agent's skill folder with the shared library.
type Check struct {
	Target   string   `json:"target"`
	Matched  int      `json:"matched"`
	Expected int      `json:"expected"`
	Status   string   `json:"status"`
	Issues   []string `json:"issues"`
	Notes    []string `json:"notes"`
}

type skillAudit struct {
	issues map[string][]string
	native Catalogue
	// plugins are enabled Claude plugins that bring skills of their own.
	plugins []string
}

var (
	exportedName = regexp.MustCompile(`[^a-zA-Z0-9-]`)
	brokenShared = regexp.MustCompile(`not enabled in Codex discovery|disabled by Claude visibility override`)
)

func exportName(skill string) string { return exportedName.ReplaceAllString(skill, "-") }

func piFilters(skills []Skill) []any {
	filters := []any{"!**"}
	for _, skill := range skills {
		filters = append(filters, "+skills/"+libraryName+"/"+skill.Name)
	}
	return filters
}

func (c *Config) auditSkills(library Library, force bool) (*skillAudit, error) {
	if !force && c.audit != nil && time.Since(c.auditTime) < cacheTime {
		return c.audit, nil
	}
	audit := &skillAudit{issues: map[string][]string{}}
	enabled := library.enabled()
	c.auditCodex(audit, enabled)
	if err := c.auditClaude(audit, enabled); err != nil {
		return nil, err
	}
	openCode, err := readObject(c.home(".config/opencode/opencode.jsonc"))
	if err != nil {
		return nil, err
	}
	if len(openCode.Array("skills")) > 0 {
		audit.add("opencode", "Additional OpenCode skill sources are configured")
	}
	if err := c.auditPi(audit, enabled); err != nil {
		return nil, err
	}
	for _, tool := range []string{"gemini", "copilot", "cursor"} {
		audit.add(tool, "Native/project skill discovery has no verified inventory adapter; shared files alone do not prove the total count")
	}
	c.audit = audit
	c.auditTime = time.Now()
	return audit, nil
}

func (a *skillAudit) add(tool, format string, args ...any) {
	a.issues[tool] = append(a.issues[tool], fmt.Sprintf(format, args...))
}

func (c *Config) auditCodex(audit *skillAudit, enabled []Skill) {
	native, err := c.codex.Catalogue(true)
	if err != nil {
		native = Catalogue{Warnings: []string{err.Error()}}
	}
	audit.native = native
	audit.issues["codex"] = append(audit.issues["codex"], native.Warnings...)
	expected := map[string]bool{}
	for _, skill := range enabled {
		expected[skill.Path] = true
	}
	found := map[string]bool{}
	for _, skill := range native.Skills {
		if !skill.Enabled {
			continue
		}
		file := realOr(skill.Path, skill.Path)
		switch {
		case !expected[file]:
			audit.add("codex", "%s: extra native skill", skill.Name)
		case found[file]:
			audit.add("codex", "%s: duplicate native skill", skill.Name)
		}
		found[file] = true
	}
	for _, skill := range enabled {
		if !found[skill.Path] {
			audit.add("codex", "%s: not enabled in Codex discovery", skill.Name)
		}
	}
}

func (c *Config) auditClaude(audit *skillAudit, enabled []Skill) error {
	settings, err := readObject(c.home(".claude/settings.json"))
	if err != nil {
		return err
	}
	installed, err := c.claudePlugins()
	if err != nil {
		return err
	}
	for id, value := range installed.All() {
		entry, _ := installedPlugin(value)
		path := entry.String("installPath")
		if path == "" || settings.Object("enabledPlugins").IsFalse(id) {
			continue
		}
		if containsFile(filepath.Join(path, "skills"), "SKILL.md") || containsFile(filepath.Join(path, "commands"), "*.md") {
			audit.add("claude", "%s: enabled plugin contributes skills/commands", id)
			audit.plugins = append(audit.plugins, id)
		}
	}
	overrides := settings.Object("skillOverrides")
	for _, skill := range enabled {
		if overrides.String(skill.Name) == "off" {
			audit.add("claude", "%s: disabled by Claude visibility override", skill.Name)
		}
	}
	if !settings.IsTrue("disableBundledSkills") {
		audit.add("claude", "Bundled Claude skills are not disabled")
	}
	if overrides.String("doctor") != "off" {
		audit.add("claude", "Claude doctor skill is not disabled")
	}
	if !settings.IsFalse("syncClaudeAiSkills") {
		audit.add("claude", "Claude web skill sync is not disabled")
	}
	for _, name := range commandNames(c.home(".claude/commands"), "") {
		if overrides.String(name) != "off" {
			audit.add("claude", "%s: user slash command adds a skill", name)
		}
	}
	return nil
}

func (c *Config) auditPi(audit *skillAudit, enabled []Skill) error {
	settings, err := readObject(c.home(".pi/agent/settings.json"))
	if err != nil {
		return err
	}
	suppressed := func(value any) bool {
		object, _ := value.(*jsondoc.Object)
		skills, isList := object.Get("skills").([]any)
		return isList && len(skills) == 0
	}
	if !every(settings.Array("packages"), suppressed) {
		audit.add("pi", "Pi package skills are not suppressed")
	}
	want := piFilters(enabled)
	have := settings.Array("skills")
	missing := slices.ContainsFunc(want, func(filter any) bool { return !slices.Contains(have, filter) })
	extra := slices.ContainsFunc(have, func(filter any) bool { return !slices.Contains(want, filter) })
	if missing || extra {
		audit.add("pi", "Pi global skill filters do not restrict discovery to LX14-AI-Skills")
	}
	return nil
}

// commandNames lists Claude slash commands the way Claude names them: folder:command.
func commandNames(directory, prefix string) []string {
	var names []string
	entries, _ := os.ReadDir(directory)
	for _, entry := range entries {
		if name, ok := strings.CutSuffix(entry.Name(), ".md"); ok && entry.Type().IsRegular() {
			names = append(names, prefix+name)
		}
		if entry.IsDir() {
			names = append(names, commandNames(filepath.Join(directory, entry.Name()), prefix+entry.Name()+":")...)
		}
	}
	return names
}

func containsFile(directory, pattern string) bool {
	entries, _ := os.ReadDir(directory)
	return slices.ContainsFunc(entries, func(entry os.DirEntry) bool {
		if entry.IsDir() {
			return containsFile(filepath.Join(directory, entry.Name()), pattern)
		}
		matched, _ := filepath.Match(pattern, entry.Name())
		return matched && entry.Type().IsRegular()
	})
}

// syncChecks verifies the shared folder of every synced agent.
func (c *Config) syncChecks(saved *jsondoc.Object, library Library) ([]Check, error) {
	checks := []Check{}
	if !saved.Has("sync") {
		return checks, nil
	}
	audit, err := c.auditSkills(library, false)
	if err != nil {
		return nil, err
	}
	targets := c.targets()
	for _, tool := range saved.Object("sync").Array("targets") {
		at := slices.IndexFunc(targets, func(t syncTarget) bool { return t.Target == tool })
		if at >= 0 {
			checks = append(checks, checkTarget(targets[at], library.enabled(), audit.issues[targets[at].Target]))
		}
	}
	return checks, nil
}

func checkTarget(target syncTarget, enabled []Skill, native []string) Check {
	check := Check{Target: target.Target, Expected: len(enabled), Status: "synced", Issues: []string{}, Notes: []string{}}
	for _, issue := range native {
		// Only a broken shared set is drift. Plugin skills and missing adapters are notes.
		if brokenShared.MatchString(issue) {
			check.Issues = append(check.Issues, issue)
		} else {
			check.Notes = append(check.Notes, issue)
		}
	}
	expected := map[string]bool{}
	for _, skill := range enabled {
		name := exportName(skill.Name)
		expected[name] = true
		exported, err := filepath.EvalSymlinks(filepath.Join(target.Path, name))
		switch {
		case err != nil:
			check.Issues = append(check.Issues, skill.Name+": missing or unreadable")
		case exported != realOr(skill.folder(), ""):
			check.Issues = append(check.Issues, skill.Name+": different source folder")
		default:
			check.Matched++
		}
	}
	for _, name := range fileNames(target.Path) {
		if !expected[name] {
			check.Issues = append(check.Issues, name+": extra exported skill")
		}
	}
	if _, err := os.Lstat(target.Path); err != nil {
		check.Issues = append(check.Issues, "Shared root is missing")
	} else if !linksTo(target.Path, target.Source) {
		check.Issues = append(check.Issues, "Shared root was replaced outside Agent Hub")
	}
	if len(check.Issues) > 0 {
		check.Status = "drift"
	}
	return check
}
