package hub

import (
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"dotfiles/agent-hub/internal/jsondoc"
)

var (
	identifier  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,79}$`)
	placeholder = regexp.MustCompile(`\$\{|\{env:`)
	eventNames  = []string{"sessionStart", "promptSubmit", "beforeTool", "permissionRequest", "afterTool", "stop"}
)

func isText(value any) bool {
	text, ok := value.(string)
	return ok && strings.TrimSpace(text) != "" && !strings.Contains(text, "\x00")
}

func isPlainString(value any) bool {
	text, ok := value.(string)
	return ok && !strings.Contains(text, "\x00")
}

func isStringMap(value any) bool {
	object, ok := value.(*jsondoc.Object)
	if !ok {
		return false
	}
	for key, item := range object.All() {
		if !isText(key) || !isPlainString(item) {
			return false
		}
	}
	return true
}

func onlyKeys(object *jsondoc.Object, allowed ...string) error {
	for _, key := range object.Keys() {
		if !slices.Contains(allowed, key) {
			return errors.New("Unsupported configuration field. Keep native-only options in the native editor.")
		}
	}
	return nil
}

func hasAny(object *jsondoc.Object, keys ...string) bool {
	return slices.ContainsFunc(keys, object.Has)
}

// validateSetup rejects anything that could not be written to every agent.
func validateSetup(value any) (*jsondoc.Object, error) {
	setup, ok := value.(*jsondoc.Object)
	if !ok {
		return nil, errors.New("Shared setup must be an object.")
	}
	if err := onlyKeys(setup, "servers", "hooks"); err != nil {
		return nil, err
	}
	servers := setup.Object("servers")
	hooks, isList := setup.Get("hooks").([]any)
	if servers == nil || !isList {
		return nil, errors.New("Shared setup requires servers and hooks.")
	}
	if len(jsondoc.Stringify(setup)) > maxDocument {
		return nil, errors.New("Shared setup exceeds 2 MB.")
	}
	for name, item := range servers.All() {
		server, ok := item.(*jsondoc.Object)
		if !ok || !identifier.MatchString(name) {
			return nil, errors.New("Use a server name with letters, numbers, underscores, and hyphens.")
		}
		if err := validateServer(server); err != nil {
			return nil, err
		}
	}
	names := map[string]bool{}
	for _, item := range hooks {
		hook, ok := item.(*jsondoc.Object)
		if !ok {
			return nil, errors.New("Each hook must be an object.")
		}
		if err := validateHook(hook, names); err != nil {
			return nil, err
		}
	}
	return setup, nil
}

func validateServer(server *jsondoc.Object) error {
	if err := onlyKeys(server, "type", "command", "args", "env", "url", "headers", "enabled"); err != nil {
		return err
	}
	if !isBool(server.Get("enabled")) {
		return errors.New("Each server requires boolean enabled.")
	}
	switch server.Get("type") {
	case "stdio":
		args, isList := server.Get("args").([]any)
		if !isText(server.Get("command")) || server.Has("args") && (!isList || !every(args, isPlainString)) {
			return errors.New("Stdio servers require a command and optional string arguments.")
		}
		if server.Has("env") && !isStringMap(server.Get("env")) {
			return errors.New("Environment values must be strings.")
		}
		if hasAny(server, "url", "headers") {
			return errors.New("Stdio servers cannot have HTTP fields.")
		}
	case "http":
		if !isHTTPURL(server.String("url")) {
			return errors.New("HTTP servers require an absolute HTTP(S) URL without embedded credentials.")
		}
		if server.Has("headers") && !isStringMap(server.Get("headers")) {
			return errors.New("HTTP headers must be strings.")
		}
		if hasAny(server, "command", "args", "env") {
			return errors.New("HTTP servers cannot have process fields.")
		}
	default:
		return errors.New("Server type must be stdio or http.")
	}
	// Each agent interpolates differently, so a copied placeholder would change its meaning.
	if placeholder.MatchString(jsondoc.Stringify(server)) {
		return errors.New("Native environment placeholders are not portable. Use native configuration for environment references.")
	}
	return nil
}

func isHTTPURL(text string) bool {
	parsed, err := url.Parse(text)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" && parsed.User == nil
}

func validateHook(hook *jsondoc.Object, names map[string]bool) error {
	if err := onlyKeys(hook, "id", "event", "command", "context", "text", "skill", "enabled", "disabledAgents"); err != nil {
		return err
	}
	id := hook.String("id")
	if !identifier.MatchString(id) || names[id] || !isBool(hook.Get("enabled")) {
		return errors.New("Hooks require a unique id and boolean enabled.")
	}
	names[id] = true
	sources := 0
	for _, key := range []string{"command", "context", "text", "skill"} {
		if hook.Has(key) {
			sources++
		}
	}
	if sources != 1 {
		return errors.New("Choose exactly one hook source: context text, skill reference, existing context, or command.")
	}
	if isContextHook(hook) {
		if err := validateContext(hook); err != nil {
			return err
		}
	} else if !slices.Contains(eventNames, hook.String("event")) || !isText(hook.Get("command")) {
		return errors.New("Commands require a supported event and nonempty command.")
	}
	return validateOptOuts(hook)
}

func validateContext(hook *jsondoc.Object) error {
	if hook.String("event") != "sessionStart" {
		return errors.New("Context hooks run at session start.")
	}
	if hook.Has("context") && contextFiles[hook.String("context")] == "" {
		return errors.New("Choose a known shared context.")
	}
	if hook.Has("text") && !isText(hook.Get("text")) {
		return errors.New("Context text must not be empty.")
	}
	if skill := hook.String("skill"); hook.Has("skill") && (!skillName.MatchString(skill) || len(skill) > 80) {
		return errors.New("Choose a shared skill name.")
	}
	return nil
}

func validateOptOuts(hook *jsondoc.Object) error {
	if !hook.Has("disabledAgents") {
		return nil
	}
	agents, isList := hook.Get("disabledAgents").([]any)
	seen := map[string]bool{}
	for _, item := range agents {
		agent, _ := item.(string)
		if !isKnownTool(agent) || seen[agent] {
			isList = false
			break
		}
		seen[agent] = true
	}
	if !isList {
		return errors.New("Disabled agents must be unique known agent IDs.")
	}
	return nil
}
