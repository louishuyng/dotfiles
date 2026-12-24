package hub

import (
	"errors"
	"slices"
	"strings"

	"dotfiles/agent-hub/internal/jsondoc"
)

// adapter says where an agent keeps its MCP servers.
type adapter struct {
	tool, path string
	section    []string
}

var adapters = []adapter{
	{"codex", ".codex/config.toml", []string{"mcp_servers"}},
	{"claude", ".claude.json", []string{"mcpServers"}},
	{"opencode", ".config/opencode/opencode.jsonc", []string{"mcp", "servers"}},
	{"gemini", ".gemini/settings.json", []string{"mcpServers"}},
	{"cursor", ".cursor/mcp.json", []string{"mcpServers"}},
	{"copilot", ".copilot/mcp-config.json", []string{"mcpServers"}},
	{"pi", ".pi/agent/mcp.json", []string{"mcpServers"}},
	{"grok-build", ".grok/config.toml", []string{"mcp_servers"}},
}

func (a adapter) isTOML() bool { return strings.HasSuffix(a.path, ".toml") }

func adapterFor(tool string) (adapter, bool) {
	at := slices.IndexFunc(adapters, func(a adapter) bool { return a.tool == tool })
	if at < 0 {
		return adapter{}, false
	}
	return adapters[at], true
}

var claudeEvents = map[string]string{
	"sessionStart":      "SessionStart",
	"promptSubmit":      "UserPromptSubmit",
	"beforeTool":        "PreToolUse",
	"permissionRequest": "PermissionRequest",
	"afterTool":         "PostToolUse",
	"stop":              "Stop",
}

// hookEventNames translates shared events; a missing one has no native equivalent.
var hookEventNames = map[string]map[string]string{
	"codex":      claudeEvents,
	"claude":     claudeEvents,
	"gemini":     {"sessionStart": "SessionStart", "beforeTool": "BeforeTool", "afterTool": "AfterTool"},
	"cursor":     {"sessionStart": "sessionStart", "beforeTool": "preToolUse", "afterTool": "postToolUse", "stop": "stop"},
	"grok-build": {"sessionStart": "SessionStart", "promptSubmit": "UserPromptSubmit", "beforeTool": "PreToolUse", "afterTool": "PostToolUse", "stop": "Stop"},
}

// contextTools can receive session-start context, through hooks or an extension of their own.
var contextTools = []string{"codex", "claude", "gemini", "cursor", "opencode", "pi", "grok-build"}

func objectOr(value any) *jsondoc.Object {
	if object, ok := value.(*jsondoc.Object); ok {
		return object
	}
	return jsondoc.NewObject()
}

// exportServer writes a shared server in one agent's own format.
func exportServer(tool string, server *jsondoc.Object) *jsondoc.Object {
	if server.String("type") == "stdio" {
		args := append([]any{}, server.Array("args")...)
		env := objectOr(server.Get("env"))
		if tool == "opencode" {
			return jsondoc.NewObject("type", "local", "command", append([]any{server.Get("command")}, args...), "environment", env)
		}
		native := jsondoc.NewObject()
		switch tool {
		case "claude":
			native.Set("type", "stdio")
		case "copilot":
			native.Set("type", "local")
			native.Set("tools", []any{"*"})
		}
		native.Set("command", server.Get("command"))
		native.Set("args", args)
		native.Set("env", env)
		return native
	}
	address := server.Get("url")
	headers := objectOr(server.Get("headers"))
	switch tool {
	case "codex":
		return jsondoc.NewObject("url", address, "http_headers", headers)
	case "opencode":
		native := jsondoc.NewObject("type", "remote", "url", address, "headers", headers)
		if headers.Len() > 0 {
			native.Set("oauth", false)
		}
		return native
	case "gemini":
		return jsondoc.NewObject("httpUrl", address, "headers", headers)
	case "claude":
		return jsondoc.NewObject("type", "http", "url", address, "headers", headers)
	case "copilot":
		return jsondoc.NewObject("type", "http", "url", address, "headers", headers, "tools", []any{"*"})
	}
	return jsondoc.NewObject("url", address, "headers", headers)
}

// importServer turns a native server into a shared one, and refuses options it would lose.
func importServer(tool string, value any) (*jsondoc.Object, error) {
	native, ok := value.(*jsondoc.Object)
	if !ok {
		return nil, errors.New("Invalid native server.")
	}
	for _, flag := range []string{"enabled", "disabled"} {
		if native.Has(flag) && !isBool(native.Get(flag)) {
			return nil, errors.New("Native enablement must be boolean.")
		}
	}
	command := native.Get("command")
	isProcess := command != nil && command != ""
	allowed := []string{"type", "url", "httpUrl", "headers", "http_headers", "enabled", "disabled", "tools", "oauth"}
	transports := []any{"remote", "http"}
	if isProcess {
		allowed = []string{"type", "command", "args", "env", "environment", "enabled", "disabled", "tools"}
		transports = []any{"local", "stdio"}
	}
	if err := onlyKeys(native, allowed...); err != nil {
		return nil, err
	}
	if native.Get("tools") != nil && !jsondoc.Equal(native.Get("tools"), []any{"*"}) {
		return nil, errors.New("Native tool filters cannot be shared safely.")
	}
	if native.Has("oauth") && !native.IsFalse("oauth") {
		return nil, errors.New("Native OAuth options cannot be shared safely.")
	}
	if native.IsFalse("oauth") && native.Object("headers").Len() == 0 {
		return nil, errors.New("Native OAuth disablement without static headers cannot be shared safely.")
	}
	if kind := native.Get("type"); kind != nil && kind != "" && !slices.Contains(transports, kind) {
		return nil, errors.New("Native transport is not supported.")
	}
	enabled := !native.IsFalse("enabled") && !native.IsTrue("disabled")
	server := jsondoc.NewObject("type", "http", "url", firstSet(native, "httpUrl", "url"), "headers", objectOr(firstSet(native, "http_headers", "headers")), "enabled", enabled)
	if isProcess {
		args := firstSet(native, "args")
		if tool == "opencode" {
			parts, _ := command.([]any)
			if len(parts) == 0 {
				return nil, errors.New("OpenCode commands must be nonempty arrays.")
			}
			command = parts[0]
			args = parts[1:]
		}
		if args == nil {
			args = []any{}
		}
		server = jsondoc.NewObject("type", "stdio", "command", command, "args", args, "env", objectOr(firstSet(native, "environment", "env")), "enabled", enabled)
	}
	return server, validateServer(server)
}

func firstSet(object *jsondoc.Object, keys ...string) any {
	for _, key := range keys {
		if value := object.Get(key); value != nil {
			return value
		}
	}
	return nil
}

func shellQuote(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

// hookEntry registers a shared hook in one agent's own format.
func (s *Shared) hookEntry(tool string, hook *jsondoc.Object) *jsondoc.Object {
	text := hook.String("command")
	event := hook.String("event")
	if isContextHook(hook) {
		words := []string{s.config.home(binaryPath), "-root", s.config.Root, "hook", tool, hook.String("id"), hookEventNames[tool][event]}
		for i, word := range words {
			words[i] = shellQuote(word)
		}
		text = strings.Join(words, " ")
	}
	if tool == "cursor" {
		return jsondoc.NewObject("command", text)
	}
	entry := jsondoc.NewObject()
	hasMatcher := !slices.Contains([]string{"stop", "sessionStart", "promptSubmit"}, event)
	switch {
	// Grok's matcher is a regular expression, and leaving it out matches every tool.
	case tool == "grok-build" || !hasMatcher:
	case tool == "gemini":
		entry.Set("matcher", ".*")
	default:
		entry.Set("matcher", "*")
	}
	entry.Set("hooks", []any{jsondoc.NewObject("type", "command", "command", text)})
	return entry
}
