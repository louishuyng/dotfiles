package hub

import (
	"errors"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"dotfiles/agent-hub/internal/jsondoc"
)

const sharedExample = `{
	"servers": {
		"local": {"type": "stdio", "command": "node", "args": ["server.mjs"], "enabled": true},
		"remote": {"type": "http", "url": "https://mcp.example.com/mcp", "enabled": true}
	},
	"hooks": [{"id": "audit", "event": "afterTool", "command": "/usr/bin/true", "enabled": true}]
}`

type sharedFixture struct {
	fixture
	*Shared
}

func newSharedFixture(t *testing.T) sharedFixture {
	t.Helper()
	f := newFixture(t)
	ok(t, os.MkdirAll(f.ai("config"), 0o755))
	shared := NewShared(f.Config)
	shared.tools = func() []sharedTool {
		var tools []sharedTool
		for _, id := range []string{"codex", "claude", "opencode", "gemini", "cursor", "copilot", "pi", "droid"} {
			tools = append(tools, sharedTool{ID: id, Name: id, Available: true, MCP: id != "droid", Hooks: slices.Contains(contextTools, id)})
		}
		return tools
	}
	return sharedFixture{f, shared}
}

func (f sharedFixture) try(value any) (SharedState, error) {
	f.t.Helper()
	_, revision, err := f.source()
	ok(f.t, err)
	return f.Save(value, revision)
}

func (f sharedFixture) save(value any) SharedState {
	f.t.Helper()
	return must[SharedState](f.t)(f.try(value))
}

func (f sharedFixture) servers(tool string) *jsondoc.Object {
	f.t.Helper()
	return must[nativeSetup](f.t)(f.native(tool)).servers
}

func (s SharedState) target(id string) Target {
	return s.Targets[slices.IndexFunc(s.Targets, func(t Target) bool { return t.ID == id })]
}

// with returns the example after a change to the server named local.
func with(t *testing.T, key string, value any) *jsondoc.Object {
	setup := parse(t, sharedExample).(*jsondoc.Object)
	setup.Object("servers").Object("local").Set(key, value)
	return setup
}

func TestGrokBuildReceivesServersHooksAndRules(t *testing.T) {
	f := newSharedFixture(t)
	ok(t, os.MkdirAll(f.home(".grok"), 0o755))
	put(t, f.ai("skills/i-have-adhd/SKILL.md"), skillText("i-have-adhd", "\nStay short.\n"))
	f.tools = f.detectTools
	setup := parse(t, sharedExample).(*jsondoc.Object)
	setup.Set("hooks", append(setup.Array("hooks"), parse(t, `{"id":"adhd","context":"adhd","event":"sessionStart","enabled":true,"disabledAgents":[]}`)))
	result := f.save(setup)
	servers := must[*jsondoc.Object](t)(jsondoc.ParseTOML(text(t, f.home(".grok/config.toml")))).Object("mcp_servers")
	same(t, servers.Object("local").Get("command"), "node")
	same(t, servers.Object("remote").Get("url"), "https://mcp.example.com/mcp")
	hooks := object(t, f.home(".grok/hooks/agent-hub.json")).Object("hooks")
	same(t, hooks.Get("PostToolUse"), parse(t, `[{"hooks":[{"type":"command","command":"/usr/bin/true"}]}]`))
	check(t, strings.Contains(jsondoc.Stringify(hooks.Get("SessionStart")), "grok-build"), "%s", jsondoc.Stringify(hooks))
	check(t, strings.Contains(text(t, f.home(".grok/rules/agent-hub.md")), "Stay short"), "rules file lacks the context")
	same(t, result.target("grok-build").Status, "synced")
}

func TestExportsToEverySupportedAgent(t *testing.T) {
	f := newSharedFixture(t)
	result := f.save(parse(t, sharedExample))
	same(t, result.Path, f.ai("config/shared-setup.json"))
	same(t, object(t, result.Path), parse(t, sharedExample))
	shared := result.Value.Object("servers")
	for _, tool := range []string{"codex", "claude", "opencode", "gemini", "cursor", "copilot", "pi"} {
		for _, name := range shared.Keys() {
			same(t, f.servers(tool).Get(name), exportServer(tool, shared.Object(name)))
		}
		same(t, result.target(tool).Status, "synced")
	}
	cursor := object(t, f.home(".cursor/hooks.json"))
	same(t, cursor.Get("version"), int64(1))
	same(t, cursor.Object("hooks").Get("postToolUse"), parse(t, `[{"command":"/usr/bin/true"}]`))
	gemini := object(t, f.home(".gemini/settings.json")).Object("hooks").Array("AfterTool")[0].(*jsondoc.Object)
	check(t, regexp.MustCompile(gemini.String("matcher")).MatchString("read_file"), "matcher %q", gemini.String("matcher"))
	same(t, result.target("droid").Status, "unsupported")
	info, err := os.Stat(f.file)
	ok(t, err)
	check(t, info.Mode().Perm() == 0o600, "mode %v", info.Mode())
	tools := f.detectTools()
	check(t, tools[slices.IndexFunc(tools, func(t sharedTool) bool { return t.ID == "cursor" })].Available, "Cursor needs its CLI")
}

func TestPromptAndApprovalHooksMapWhereTheyExist(t *testing.T) {
	f := newSharedFixture(t)
	result := f.save(parse(t, `{"servers":{},"hooks":[
		{"id":"prompt","event":"promptSubmit","command":"/usr/bin/true","enabled":true},
		{"id":"approval","event":"permissionRequest","command":"/usr/bin/true","enabled":true}]}`))
	claude := object(t, f.home(".claude/settings.json")).Object("hooks")
	same(t, claude.Get("UserPromptSubmit"), parse(t, `[{"hooks":[{"type":"command","command":"/usr/bin/true"}]}]`))
	same(t, claude.Get("PermissionRequest"), parse(t, `[{"matcher":"*","hooks":[{"type":"command","command":"/usr/bin/true"}]}]`))
	codex := object(t, f.home(".codex/hooks.json")).Object("hooks")
	check(t, codex.Has("UserPromptSubmit") && codex.Has("PermissionRequest"), "%s", jsondoc.Stringify(codex))
	for _, tool := range []string{"gemini", "cursor"} {
		check(t, contains(result.target(tool).Notes, "approval: permissionRequest has no equivalent"), "%v", result.target(tool).Notes)
	}
}

func TestOnlyOwnedEntriesChange(t *testing.T) {
	f := newSharedFixture(t)
	file := f.home(".gemini/settings.json")
	put(t, file, "{ // keep comment\n\"private\":\"PRIVATE\", \"mcpServers\":{\"unrelated\":{\"command\":\"native\"}},\"hooks\":{\"AfterTool\":[{\"hooks\":[{\"type\":\"command\",\"command\":\"native hook\"}]}]}}")
	f.save(parse(t, sharedExample))
	setup := with(t, "args", []any{"changed.mjs"})
	setup.Object("servers").Object("remote").Set("enabled", false)
	setup.Set("hooks", []any{})
	f.save(setup)
	check(t, strings.Contains(text(t, file), "// keep comment"), "comment lost")
	same(t, object(t, file), parse(t, `{"private":"PRIVATE",
		"mcpServers":{"unrelated":{"command":"native"},"local":{"command":"node","args":["changed.mjs"],"env":{}}},
		"hooks":{"AfterTool":[{"hooks":[{"type":"command","command":"native hook"}]}]}}`))
	snapshot := must[SharedState](t)(f.Snapshot())
	check(t, !strings.Contains(string(must[[]byte](t)(marshal(snapshot))), "PRIVATE"), "snapshot leaks a private field")
	check(t, slices.Contains(snapshot.target("gemini").Extra, "unrelated"), "%v", snapshot.target("gemini").Extra)
	f.save(parse(t, `{"servers":{},"hooks":[]}`))
	for _, tool := range []string{"cursor", "codex"} {
		check(t, f.servers(tool).Len() == 0, "%s still has servers", tool)
	}
}

func TestConflictsBlockOnlyTheirAgent(t *testing.T) {
	f := newSharedFixture(t)
	put(t, f.home(".cursor/mcp.json"), `{"mcpServers":{"local":{"command":"keep-me"}}}`)
	put(t, f.home(".gemini/settings.json"), "bad SECRET")
	result := f.save(parse(t, sharedExample))
	same(t, f.servers("cursor").Object("local").Get("command"), "keep-me")
	same(t, f.servers("claude").Object("local").Get("command"), "node")
	same(t, result.target("cursor").Status, "error")
	check(t, !strings.Contains(string(must[[]byte](t)(marshal(result))), "SECRET"), "result quotes the broken file")
}

func TestImportsDetectStaleRevisionsAndLossyOptions(t *testing.T) {
	f := newSharedFixture(t)
	put(t, f.home(".claude.json"), `{"private":"secret","mcpServers":{"imported":{"type":"http","url":"https://mcp.example.com/mcp"}}}`)
	state := must[SharedState](t)(f.Snapshot())
	candidate := state.Imports[slices.IndexFunc(state.Imports, func(i Import) bool { return i.Tool == "claude" })]
	_, err := f.Shared.Import(candidate.Tool, candidate.Name, "stale", state.Revision)
	rejects(t, err, "Native server changed")
	state = must[SharedState](t)(f.Shared.Import(candidate.Tool, candidate.Name, candidate.Revision, state.Revision))
	check(t, state.Value.Object("servers").Object("imported").IsTrue("enabled"), "import is not enabled")
	same(t, f.servers("cursor").Object("imported").Get("url"), "https://mcp.example.com/mcp")
	_, err = f.Save(parse(t, sharedExample), "stale")
	rejects(t, err, "Reload before saving")
	for _, lossy := range []struct{ tool, server, reason string }{
		{"codex", `{"command":"node","startup_timeout_sec":60}`, "Unsupported configuration field"},
		{"opencode", `{"type":"local","command":"node"}`, "nonempty arrays"},
		{"opencode", `{"type":"remote","url":"https://mcp.example.com/mcp","oauth":false}`, "OAuth disablement"},
	} {
		_, err := importServer(lossy.tool, parse(t, lossy.server))
		rejects(t, err, lossy.reason)
	}
}

func TestFailedTransactionRollsBackAndRecoveryRespectsOutsideEdits(t *testing.T) {
	f := newSharedFixture(t)
	f.save(parse(t, sharedExample))
	before := text(t, f.file)
	failed := false
	f.write = func(path, content string) error {
		if !failed && strings.HasSuffix(path, ".cursor/mcp.json") {
			failed = true
			return errors.New("disk failure")
		}
		return writeAtomic(path, content)
	}
	_, err := f.try(with(t, "command", "updated"))
	rejects(t, err, "disk failure")
	same(t, f.servers("codex").Object("local").Get("command"), "node")
	// The source is saved first, so a retry applies what the user asked for.
	setup, _, err := f.source()
	ok(t, err)
	same(t, setup.Object("servers").Object("local").Get("command"), "updated")

	change := fileChange{f.file, &before, jsondoc.Stringify(setup)}
	journal := jsondoc.Stringify(jsondoc.NewObject("changes", []any{change.record()}))
	put(t, f.journal, journal)
	put(t, f.file, change.after)
	ok(t, f.Recover())
	same(t, text(t, f.file), before)
	put(t, f.journal, journal)
	put(t, f.file, "external")
	rejects(t, f.Recover(), "configuration changed after interrupted sync")
	same(t, text(t, f.file), "external")
}

func TestSourceEditsReconcileAndSymlinkEscapesFail(t *testing.T) {
	f := newSharedFixture(t)
	f.save(parse(t, sharedExample))
	setup := with(t, "command", "next")
	setup.Set("hooks", append(setup.Array("hooks"), parse(t, `{"id":"finish","event":"stop","command":"/usr/bin/true","enabled":true}`)))
	put(t, f.file, jsondoc.Stringify(setup))
	result := must[SharedState](t)(f.Reconcile())
	same(t, f.servers("cursor").Object("local").Get("command"), "next")
	check(t, contains(result.target("gemini").Notes, "no equivalent"), "%v", result.target("gemini").Notes)
	cursor := f.home(".cursor/mcp.json")
	put(t, f.home("outside.json"), "{}")
	ok(t, os.Remove(cursor))
	link(t, f.home("outside.json"), cursor)
	_, err := f.native("cursor")
	rejects(t, err, "leaves its managed root")
}

func TestValidationRejectsBadSetups(t *testing.T) {
	hook := func(fields string) string { return `{"servers":{},"hooks":[{` + fields + `}]}` }
	for _, invalid := range []string{
		`null`, `{}`, `{"servers":[],"hooks":[]}`,
		`{"servers":{"bad":{"type":"http","url":"file:///tmp/key","enabled":true}},"hooks":[]}`,
		hook(`"id":"x","event":"anything","command":"true","enabled":true`),
		hook(`"id":"x","text":"a","skill":"example","event":"sessionStart","enabled":true`),
		hook(`"id":"x","text":"","event":"sessionStart","enabled":true`),
		hook(`"id":"x","text":"a","event":"beforeTool","enabled":true`),
		hook(`"id":"x","skill":"../outside","event":"sessionStart","enabled":true`),
	} {
		_, err := validateSetup(parse(t, invalid))
		check(t, err != nil, "accepted %s", invalid)
	}
	_, err := validateSetup(with(t, "env", jsondoc.NewObject("KEY", "${env:SECRET}")))
	rejects(t, err, "not portable")
	_, err = validateSetup(parse(t, hook(`"id":"x","context":"adhd","event":"sessionStart","enabled":true,"disabledAgents":["unknown"]`)))
	rejects(t, err, "known agent IDs")
	_, err = validateSetup(parse(t, hook(`"context":"adhd","event":"sessionStart","enabled":true`)))
	rejects(t, err, "unique id")
}

func TestFirstCursorHookFileIsValid(t *testing.T) {
	f := newSharedFixture(t)
	f.register(f.hookFile("cursor"))
	doc := f.document("hooks:cursor")
	same(t, parse(t, doc.Content), parse(t, `{"version":1,"hooks":{}}`))
	same(t, doc.Path, f.ai("hooks/cursor.json"))
}
