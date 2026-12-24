package hub

import (
	"path/filepath"

	"dotfiles/agent-hub/internal/jsondoc"
)

// enforceNativeSkills turns off every skill source that competes with the shared library.
func (c *Config) enforceNativeSkills(library Library, audit *skillAudit) error {
	if err := c.codex.SetLibrarySkills(codexPreferences(library, audit.native)); err != nil {
		return err
	}
	if err := c.enforceClaude(library, audit); err != nil {
		return err
	}
	if err := c.enforceOpenCode(); err != nil {
		return err
	}
	if err := c.enforcePi(library); err != nil {
		return err
	}
	for _, id := range []string{"native:codex", "native:claude", "native:opencode-skills", "native:pi"} {
		if err := c.captureSource(id); err != nil {
			return err
		}
	}
	c.forgetNative()
	return nil
}

func codexPreferences(library Library, native Catalogue) []SkillPreference {
	expected := map[string]bool{}
	seen := map[string]int{}
	var preferences []SkillPreference
	set := func(path string, enabled bool) {
		if at, ok := seen[path]; ok {
			preferences[at].Enabled = enabled
			return
		}
		seen[path] = len(preferences)
		preferences = append(preferences, SkillPreference{Path: path, Enabled: enabled})
	}
	for _, skill := range library.Skills {
		expected[skill.Path] = skill.Enabled
		set(skill.Path, skill.Enabled)
	}
	for _, skill := range native.Skills {
		set(skill.Path, expected[realOr(skill.Path, skill.Path)])
	}
	return preferences
}

func (c *Config) enforceClaude(library Library, audit *skillAudit) error {
	saved, err := c.readState()
	if err != nil {
		return err
	}
	type change struct {
		path  []string
		value any
	}
	changes := []change{
		{[]string{"disableBundledSkills"}, true},
		{[]string{"skillOverrides", "doctor"}, "off"},
		{[]string{"syncClaudeAiSkills"}, false},
	}
	for _, skill := range library.Skills {
		visibility := "off"
		if skill.Enabled {
			visibility = "on"
		}
		changes = append(changes, change{[]string{"skillOverrides", skill.Name}, visibility})
	}
	for _, name := range commandNames(c.home(".claude/commands"), "") {
		changes = append(changes, change{[]string{"skillOverrides", name}, "off"})
	}
	// Disabling a plugin also removes its hooks, so it needs the owner's recorded consent.
	if saved.IsTrue("strictPluginConsent") {
		for _, id := range audit.plugins {
			changes = append(changes, change{[]string{"enabledPlugins", id}, false})
		}
	}
	return c.editNative(".claude/settings.json", func(text string) (string, error) {
		for _, change := range changes {
			if text, err = jsondoc.Edit(text, change.path, change.value); err != nil {
				return "", err
			}
		}
		return text, nil
	})
}

func (c *Config) enforceOpenCode() error {
	return c.editNative(".config/opencode/opencode.jsonc", func(text string) (string, error) {
		settings, err := jsondoc.ParseObject(text)
		if err != nil || len(settings.Array("skills")) == 0 {
			return text, err
		}
		return jsondoc.Edit(text, []string{"skills"}, []any{})
	})
}

func (c *Config) enforcePi(library Library) error {
	const file = ".pi/agent/settings.json"
	if !exists(c.home(file)) {
		return nil
	}
	return c.editNative(file, func(text string) (string, error) {
		settings, err := jsondoc.ParseObject(text)
		if err != nil {
			return "", err
		}
		before := jsondoc.Stringify(settings)
		packages := []any{}
		for _, entry := range settings.Array("packages") {
			registration, isObject := entry.(*jsondoc.Object)
			if !isObject {
				registration = jsondoc.NewObject("source", entry)
			}
			registration.Set("skills", []any{})
			packages = append(packages, registration)
		}
		settings.Set("packages", packages)
		settings.Set("skills", piFilters(library.enabled()))
		if jsondoc.Stringify(settings) == before {
			return text, nil
		}
		return jsondoc.Pretty(settings) + "\n", nil
	})
}

// editNative rewrites a settings file through its symlink, only when the text changes.
func (c *Config) editNative(relative string, edit func(string) (string, error)) error {
	file, err := resolve(filepath.Join(c.Home, relative))
	if err != nil {
		return err
	}
	raw, err := readOr(file, "{}")
	if err != nil {
		return err
	}
	next, err := edit(raw)
	if err != nil || next == raw {
		return err
	}
	return c.write(file, next)
}
