package hub

import (
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"dotfiles/agent-hub/internal/jsondoc"
)

var frontmatter = regexp.MustCompile(`^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)`)

type skillMeta struct{ name, description string }

// parseSkill reads the YAML header every skill file starts with.
func parseSkill(content string) (skillMeta, error) {
	match := frontmatter.FindStringSubmatch(content)
	if match == nil {
		return skillMeta{}, errors.New("Add YAML frontmatter with name and description.")
	}
	var fields map[string]any
	if err := yaml.Unmarshal([]byte(match[1]+"\n"), &fields); err != nil {
		return skillMeta{}, err
	}
	name, _ := fields["name"].(string)
	description, _ := fields["description"].(string)
	if strings.TrimSpace(name) == "" || strings.TrimSpace(description) == "" {
		return skillMeta{}, errors.New("Skill name and description must be non-empty text.")
	}
	return skillMeta{name, description}, nil
}

func (d *Document) validate(content string) error {
	if len(content) > maxDocument {
		return errors.New("Content must be text shorter than 2 MB.")
	}
	switch d.format {
	case "skill":
		meta, err := parseSkill(content)
		if err != nil {
			return err
		}
		if meta.name != filepath.Base(filepath.Dir(d.Path)) {
			return errors.New("Keep the skill name equal to its source folder name.")
		}
	case "json":
		value, err := jsondoc.Parse(content)
		if err != nil {
			return errors.New("Fix the JSON syntax before saving.")
		}
		return d.validateJSON(value)
	}
	return nil
}

func (d *Document) validateJSON(value any) error {
	object, isObject := value.(*jsondoc.Object)
	list, isList := value.([]any)
	if !isObject && !isList {
		return errors.New("Expected JSON configuration.")
	}
	switch d.section {
	case "plugins":
		if !isList || !every(list, isStringOr("package")) {
			return errors.New("Each plugin needs a package string or an object with a package field.")
		}
	case "packages":
		if !isList || !every(list, isStringOr("source")) {
			return errors.New("Each package needs a source string or an object with a source field.")
		}
	case "skills", "extensions":
		if !isList || !every(list, isString) {
			return errors.New("Resource sources must be an array of paths or catalog URLs.")
		}
	case "dependencies":
		if !isObject || !every(values(object), isString) {
			return errors.New("Plugin dependencies must map package names to version strings.")
		}
	case "enabledPlugins":
		if !isObject || !every(values(object), isBool) {
			return errors.New("Plugin enablement must map plugin IDs to booleans.")
		}
	}
	if d.Kind == "hook" && (!isObject || !every(values(hookEvents(object)), isArray)) {
		return errors.New("Hook events must map to arrays of native hook registrations.")
	}
	return nil
}

// hookEvents accepts both a settings file with a hooks section and the bare section.
func hookEvents(object *jsondoc.Object) *jsondoc.Object {
	if hooks := object.Object("hooks"); hooks != nil {
		return hooks
	}
	return object
}

func every(items []any, test func(any) bool) bool {
	return !slices.ContainsFunc(items, func(item any) bool { return !test(item) })
}

func values(object *jsondoc.Object) []any {
	var items []any
	for _, value := range object.All() {
		items = append(items, value)
	}
	return items
}

func isString(value any) bool { _, ok := value.(string); return ok }
func isBool(value any) bool   { _, ok := value.(bool); return ok }
func isArray(value any) bool  { _, ok := value.([]any); return ok }

func isStringOr(field string) func(any) bool {
	return func(value any) bool {
		object, _ := value.(*jsondoc.Object)
		return isString(value) || isString(object.Get(field))
	}
}
