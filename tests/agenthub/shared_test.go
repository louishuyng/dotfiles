package agenthub

import (
	"os"
	"path/filepath"
	"testing"
)

const sharedExample = `{
	"servers": {
		"local": {"type": "stdio", "command": "node", "args": ["server.mjs"], "enabled": true},
		"remote": {"type": "http", "url": "https://mcp.example.com/mcp", "enabled": true}
	},
	"hooks": [{"id": "audit", "event": "afterTool", "command": "/usr/bin/true", "enabled": true}]
}`

// agents gives every agent with a shared setup its configuration folder.
func (w *world) agents() {
	for _, folder := range []string{".gemini", ".cursor", ".copilot", ".pi/agent", ".factory", ".grok"} {
		w.mkdir(folder)
	}
	w.mkdir(w.ai("config"))
}

func hook(fields string) string { return `{"servers":{},"hooks":[{` + fields + `}]}` }

func serverSetup(fields string) string { return `{"servers":{"local":{` + fields + `}},"hooks":[]}` }

func TestSharedSetupReachesEveryAgent(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.put(w.ai("skills/i-have-adhd/SKILL.md"), skillText("i-have-adhd", "\nStay short.\n"))
		w.serve()
		w.share(sharedExample)
		w.tree("after the first save")
		w.share(`{"servers":{
			"local":{"type":"stdio","command":"node","args":["changed.mjs","it's \"q\""],"env":{"KEY":"a b","EMPTY":""},"enabled":true},
			"remote":{"type":"http","url":"https://mcp.example.com/mcp","headers":{"Authorization":"Bearer FAKE"},"enabled":true},
			"off":{"type":"http","url":"http://localhost:1/x?y=1","enabled":false}},
			"hooks":[{"id":"adhd","context":"adhd","event":"sessionStart","enabled":true,"disabledAgents":[]},
			{"id":"all","event":"beforeTool","command":"echo hi","enabled":true},
			{"id":"prompt","event":"promptSubmit","command":"/usr/bin/true","enabled":true},
			{"id":"approval","event":"permissionRequest","command":"/usr/bin/true","enabled":true},
			{"id":"finish","event":"stop","command":"/usr/bin/true","enabled":true,"disabledAgents":["claude","pi"]},
			{"id":"never","event":"stop","command":"/usr/bin/false","enabled":false}]}`)
		w.tree("after the second save")
		w.share(`{"servers":{},"hooks":[]}`)
		w.get("/api/shared")
	})
}

func TestStaleSharedSavesAreRefused(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.serve()
		revision := w.get("/api/shared").text("revision")
		payload := `{"value":` + sharedExample + `,"revision":"` + revision + `"}`
		unsigned := w.signed("/api/shared/save", payload)
		unsigned.token = ""
		w.send(unsigned)
		w.postText("/api/shared/save", payload)
		w.postText("/api/shared/save", payload)
		w.postText("/api/shared/save", `{"revision":"`+revision+`"}`)
	})
}

func TestASharedSetupNeedsItsFolder(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		w.get("/api/shared")
		w.post("/api/shared/sync", object{})
		w.mkdir("elsewhere")
		w.remove(w.ai("config"))
		w.link("elsewhere", w.ai("config"))
		w.get("/api/shared")
		w.share(sharedExample)
		w.remove(w.ai("config"))
		w.mkdir(w.ai("config"))
		w.put("elsewhere/setup.json", sharedExample)
		w.link("elsewhere/setup.json", w.ai("config/shared-setup.json"))
		w.get("/api/shared")
		w.post("/api/shared/sync", object{})
	})
}

func TestOnlyOwnedEntriesChange(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.put(".gemini/settings.json", "{ // keep comment\n\"private\":\"PRIVATE\", \"mcpServers\":{\"unrelated\":{\"command\":\"native\"}},\"hooks\":{\"AfterTool\":[{\"hooks\":[{\"type\":\"command\",\"command\":\"native hook\"}]}]}}")
		w.put(".codex/config.toml", "# personal\nmodel = \"x\" # keep\n\n[mcp_servers.old]\ncommand = \"gone\"\nstartup_timeout_sec = 60\n\n[mcp_servers.old.env]\nA = \"1\"\n\n[projects.\"/tmp/a.b\"]\ntrust = true\nwhen = 2026-01-02\nnumbers = [1_000, 0x1F, 1.5, inf]\n")
		w.put(".grok/config.toml", "mcp_servers = { old = { command = \"x\" } }\n")
		w.serve()
		w.share(sharedExample)
		w.tree("after the first save")
		w.share(`{"servers":{"local":{"type":"stdio","command":"node","args":["changed.mjs"],"enabled":true},"remote":{"type":"http","url":"https://mcp.example.com/mcp","enabled":false}},"hooks":[]}`)
		w.get("/api/shared")
		w.tree("after the second save")
		w.put(".cursor/mcp.json", `{"mcpServers":{"local":{"command":"edited outside"}}}`)
		w.share(`{"servers":{},"hooks":[]}`)
	})
}

func TestConflictsBlockOnlyTheirAgent(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.put(".cursor/mcp.json", `{"mcpServers":{"local":{"command":"keep-me"}}}`)
		w.put(".gemini/settings.json", "bad SECRET")
		w.put(".copilot/mcp-config.json", `{"mcpServers":[]}`)
		w.put(".claude.json", `{"mcpServers":{"local":{"command":"node","args":["server.mjs"]}}}`)
		w.put(".codex/hooks.json", `{"hooks":[]}`)
		w.put(".grok/hooks/agent-hub.json", `{"hooks":{"PostToolUse":"text"}}`)
		w.serve()
		w.share(sharedExample)
	})
}

func TestImportsDetectStaleRevisionsAndLossyOptions(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.put(".claude.json", `{"private":"secret","mcpServers":{"imported":{"type":"http","url":"https://mcp.example.com/mcp"},"b ad":{"command":"x"},"sse":{"type":"sse","url":"https://a.example"}}}`)
		w.put(".codex/config.toml", "[mcp_servers.slow]\ncommand = \"node\"\nstartup_timeout_sec = 60\n[mcp_servers.fine]\ncommand = \"node\"\nargs = [\"a\"]\nenabled = false\n[mcp_servers.web]\nurl = \"https://b.example\"\nhttp_headers = { A = \"b\" }\n")
		w.put(".config/opencode/opencode.jsonc", `{"mcp":{"servers":{"text":{"type":"local","command":"node"},"list":{"type":"local","command":["node","x"],"environment":{"A":"1"}},"oauth":{"type":"remote","url":"https://mcp.example.com/mcp","oauth":false},"signed":{"type":"remote","url":"https://c.example","headers":{"A":"b"},"oauth":false}}}}`)
		w.put(".gemini/settings.json", `{"mcpServers":{"http":{"httpUrl":"https://d.example"},"placeholder":{"command":"x","env":{"A":"${B}"}},"filtered":{"command":"x","tools":["a"]},"flag":{"command":"x","enabled":"no"},"text":3}}`)
		w.serve()
		state := w.get("/api/shared")
		revision := state.text("revision")
		for _, item := range state.at("imports").([]any) {
			found := item.(object)
			w.post("/api/shared/import", object{"tool": found["tool"], "name": found["name"], "revision": "stale", "sourceRevision": revision})
		}
		for _, request := range []object{
			{"tool": "claude", "name": "imported", "revision": "x", "sourceRevision": "stale"},
			{"tool": "droid", "name": "imported"}, {"tool": "claude", "name": "../x"}, {"tool": "claude", "name": "missing", "sourceRevision": revision},
		} {
			w.post("/api/shared/import", request)
		}
		for _, item := range state.at("imports").([]any) {
			found := item.(object)
			w.post("/api/shared/import", object{"tool": found["tool"], "name": found["name"], "revision": found["revision"], "sourceRevision": w.get("/api/shared").text("revision")})
		}
	})
}

func TestAFailedTransactionRollsBack(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.serve()
		w.share(sharedExample)
		w.chmod(".cursor", 0o555)
		w.share(`{"servers":{"local":{"type":"stdio","command":"updated","args":["server.mjs"],"enabled":true}},"hooks":[]}`)
		w.chmod(".cursor", 0o755)
		w.tree("after the failure")
		w.post("/api/shared/sync", object{})
	})
}

func TestRecoveryRespectsOutsideEdits(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.serve()
		w.share(sharedExample)
		file := w.ai("config/shared-setup.json")
		journal := func(changes ...object) {
			w.put(filepath.Join(w.data, "shared-pending.json"), encode(object{"changes": changes}))
		}
		before := w.text(file)
		change := object{"file": file, "before": before, "after": `{"servers":{},"hooks":[]}`}
		journal(change)
		w.get("/api/shared")
		w.share(sharedExample)
		w.put(file, `{"servers":{},"hooks":[]}`)
		w.post("/api/shared/sync", object{})
		w.tree("after the recovery")
		journal(change)
		w.put(file, "external")
		w.post("/api/shared/sync", object{})
		w.stop()
		w.serve()
		w.state()
		w.put(file, before)
		journal(object{"file": w.path("outside.json"), "before": nil, "after": "x"})
		w.put("outside.json", "x")
		w.post("/api/shared/sync", object{})
		journal(object{"file": w.path(".cursor/mcp.json"), "before": nil, "after": w.text(".cursor/mcp.json")})
		w.post("/api/shared/sync", object{})
		w.put(filepath.Join(w.data, "shared-pending.json"), "{broken")
		w.post("/api/shared/sync", object{})
	})
}

func TestSourceEditsReconcileAndSymlinkEscapesFail(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.serve()
		w.share(sharedExample)
		w.put(w.ai("config/shared-setup.json"), `{"servers":{"local":{"type":"stdio","command":"next","enabled":true}},"hooks":[{"id":"finish","event":"stop","command":"/usr/bin/true","enabled":true}]}`)
		w.stop()
		w.serve()
		w.get("/api/shared")
		w.put("outside.json", "{}")
		w.put(w.ai("copilot.json"), "{}")
		for file, target := range map[string]string{".cursor/mcp.json": "outside.json", ".claude.json": "outside.json", ".copilot/mcp-config.json": w.ai("copilot.json")} {
			w.remove(file)
			w.link(target, file)
		}
		w.post("/api/shared/sync", object{})
	})
}

func TestValidationRejectsBadSetups(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.serve()
		revision := w.get("/api/shared").text("revision")
		for _, setup := range []string{
			`null`, `{}`, `[]`, `{"servers":[],"hooks":[]}`, `{"servers":{},"hooks":{}}`, `{"servers":{},"hooks":[],"x":1}`, `{"servers":{"bad name":{}},"hooks":[]}`, `{"servers":{"x":3},"hooks":[]}`,
			serverSetup(`"type":"http","url":"file:///tmp/key","enabled":true`), serverSetup(`"type":"http","url":"https://user:pw@a.example","enabled":true`), serverSetup(`"type":"http","url":"https://","enabled":true`),
			serverSetup(`"type":"http","url":"HTTPS://A.example","enabled":true,"command":"x"`), serverSetup(`"type":"http","url":"https://a.example","headers":{"A":1},"enabled":true`), serverSetup(`"type":"http","url":" https://a.example","enabled":true`),
			serverSetup(`"type":"http","url":"http://[::1","enabled":true`), serverSetup(`"type":"http","url":"http://a.example:port/","enabled":true`), serverSetup(`"type":"http","url":"http://a.example/%zz","enabled":true`),
			serverSetup(`"type":"stdio","command":"","enabled":true`), serverSetup(`"type":"stdio","command":"x"`), serverSetup(`"type":"stdio","command":"x","args":"y","enabled":true`), serverSetup(`"type":"stdio","command":"x","args":[1],"enabled":true`),
			serverSetup(`"type":"stdio","command":"x","env":{"":"y"},"enabled":true`), serverSetup(`"type":"stdio","command":"x\u0000","enabled":true`), serverSetup(`"type":"stdio","command":"x","url":"y","enabled":true`), serverSetup(`"type":"stdio","command":"x","cwd":"y","enabled":true`),
			serverSetup(`"type":"stdio","command":"x","env":{"KEY":"${env:SECRET}"},"enabled":true`), serverSetup(`"type":"stdio","command":"{env:X}","enabled":true`), serverSetup(`"type":"sse","enabled":true`),
			hook(`"id":"x","event":"anything","command":"true","enabled":true`), hook(`"id":"x","text":"a","skill":"example","event":"sessionStart","enabled":true`), hook(`"id":"x","text":"","event":"sessionStart","enabled":true`),
			hook(`"id":"x","text":"a","event":"beforeTool","enabled":true`), hook(`"id":"x","skill":"../outside","event":"sessionStart","enabled":true`), hook(`"id":"x","context":"none","event":"sessionStart","enabled":true`),
			hook(`"id":"x","context":"adhd","event":"sessionStart","enabled":true,"disabledAgents":["unknown"]`), hook(`"id":"x","context":"adhd","event":"sessionStart","enabled":true,"disabledAgents":["pi","pi"]`), hook(`"id":"x","text":"a","event":"sessionStart","enabled":true,"disabledAgents":null`),
			hook(`"context":"adhd","event":"sessionStart","enabled":true`), hook(`"id":"x","event":"stop","command":"a","enabled":true},{"id":"x","event":"stop","command":"a","enabled":true`), hook(`"id":"x","event":"stop","command":"a","enabled":true,"extra":1`),
			hook(`"id":"x","context":"adhd","event":"sessionStart","enabled":true`), `{"servers":{},"hooks":[3]}`,
		} {
			w.postText("/api/shared/save", `{"value":`+setup+`,"revision":"`+revision+`"}`)
		}
		w.postText("/api/shared/save", `{"value":`+hook(`"id":"x","event":"stop","command":"`+string(make2MB())+`","enabled":true`)+`,"revision":"`+revision+`"}`)
	})
}

func TestContextSourcesAreCheckedBeforeSaving(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.serve()
		setup := hook(`"id":"custom","skill":"missing","event":"sessionStart","enabled":true`)
		w.share(setup)
		w.put("outside.md", "Do not read this outside file")
		w.link("outside.md", w.ai("skills/missing/SKILL.md"))
		w.share(setup)
		w.get("/api/shared")
		_, err := os.Stat(w.ai("config/shared-setup.json"))
		w.record("the setup is missing: %t", os.IsNotExist(err))
	})
}
