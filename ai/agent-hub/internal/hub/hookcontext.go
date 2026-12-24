package hub

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"dotfiles/agent-hub/internal/jsondoc"
)

// contextFiles are the shared texts a hook can name instead of a skill.
var contextFiles = map[string]string{
	"adhd":         "skills/i-have-adhd/SKILL.md",
	"ponytail":     "skills/ponytail/SKILL.md",
	"instructions": "AGENTS.md",
}

type hookContext struct{ path, content string }

func isContextHook(hook *jsondoc.Object) bool {
	return hook.Has("context") || hook.Has("text") || hook.Has("skill")
}

func enabledFor(hook *jsondoc.Object, tool string) bool {
	return hook.IsTrue("enabled") && !slices.Contains(hook.Array("disabledAgents"), any(tool))
}

func hooksOf(setup *jsondoc.Object) []*jsondoc.Object {
	var hooks []*jsondoc.Object
	for _, item := range setup.Array("hooks") {
		if hook, ok := item.(*jsondoc.Object); ok {
			hooks = append(hooks, hook)
		}
	}
	return hooks
}

// readContext loads the text a context hook adds to a session. root is the ai folder.
func readContext(root string, hook *jsondoc.Object) (hookContext, error) {
	path, body, err := contextBody(root, hook)
	if err != nil {
		return hookContext{}, err
	}
	if len(body) > maxDocument {
		return hookContext{}, errors.New("Hook context exceeds 2 MB.")
	}
	if !hook.Has("text") {
		body = strings.TrimSpace(frontmatter.ReplaceAllString(body, ""))
	}
	content := "Shared " + hook.String("id") + " hook is active. Apply these instructions for this session:\n\n" + body
	return hookContext{path, content}, nil
}

func contextBody(root string, hook *jsondoc.Object) (path, body string, err error) {
	if hook.Has("text") {
		text := hook.String("text")
		if strings.TrimSpace(text) == "" {
			return "", "", errors.New("Context text must not be empty.")
		}
		return filepath.Join(root, "config/shared-setup.json"), text, nil
	}
	if hook.Has("skill") {
		path, err = skillContextPath(root, hook.String("skill"))
	} else {
		name, known := contextFiles[hook.String("context")]
		if !known {
			return "", "", errors.New("Unknown shared hook context.")
		}
		path = filepath.Join(root, name)
	}
	if err != nil {
		return "", "", err
	}
	content, err := os.ReadFile(path)
	return path, string(content), err
}

func skillContextPath(root, skill string) (string, error) {
	if !skillName.MatchString(skill) {
		return "", errors.New("Choose a shared skill name.")
	}
	skills, err := filepath.EvalSymlinks(filepath.Join(root, "skills"))
	if err != nil {
		return "", err
	}
	path := filepath.Join(root, "skills", skill, "SKILL.md")
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if !inside(skills, target) {
		return "", errors.New("Skill context must resolve inside ai/skills.")
	}
	return path, nil
}

// HookContexts returns the texts one agent should receive; an empty id selects every hook.
func HookContexts(root, tool, id string) ([]string, error) {
	setup, err := readObject(filepath.Join(root, "ai/config/shared-setup.json"))
	if err != nil {
		return nil, err
	}
	contexts := []string{}
	for _, hook := range hooksOf(setup) {
		if !isContextHook(hook) || id != "" && hook.String("id") != id || !enabledFor(hook, tool) {
			continue
		}
		context, err := readContext(filepath.Join(root, "ai"), hook)
		if err != nil {
			return nil, err
		}
		contexts = append(contexts, context.content)
	}
	return contexts, nil
}

// HookOutput is the JSON a native session-start hook prints.
func HookOutput(root, tool, id, event string) (*jsondoc.Object, error) {
	if id == "" || event == "" || hookEventNames[tool] == nil {
		return nil, errors.New("Use hook <agent> <hook-id> <event>.")
	}
	contexts, err := HookContexts(root, tool, id)
	if err != nil {
		return nil, errors.New("Shared hook configuration could not be loaded. Check dotfiles/ai.")
	}
	if len(contexts) == 0 {
		return jsondoc.NewObject(), nil
	}
	content := strings.Join(contexts, "\n\n")
	if tool == "cursor" {
		return jsondoc.NewObject("additional_context", content), nil
	}
	return jsondoc.NewObject("hookSpecificOutput", jsondoc.NewObject("hookEventName", event, "additionalContext", content)), nil
}
