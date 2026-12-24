package agenthub

import (
	"net/http"
	"os"
	"strings"
	"testing"
)

// A trap ends the whole new program, so nothing it reads may cause one.
func TestHostileInputKeepsTheServerRunning(t *testing.T) {
	if testing.Short() {
		t.Skip("reads large files")
	}
	t.Parallel()
	w := newWorld(t, actual, fixtureTime)
	defer w.wipe()
	w.agents()
	w.serve()
	defer w.stop()
	ask := func(cause string) {
		t.Helper()
		for _, path := range append([]string{"/api/state", "/api/shared", "/api/vendors", "/api/document?id=hooks%3Aclaude", "/api/usage?days=366", "/document?id=hooks%3Aclaude"}, append(navigation, "/api/health")...) {
			if answer := w.get(path); path == "/api/health" && answer.status != http.StatusOK {
				t.Errorf("after %s the server answered %d", cause, answer.status)
			}
		}
	}
	deep := strings.Repeat("[", 200_000)
	objects := strings.Repeat(`{"a":`, 100_000)
	contents := map[string]string{
		"nothing": "", "a zero byte": "\x00", "deep lists": deep, "deep objects": objects, "closed deep lists": deep + strings.Repeat("]", 200_000),
		"a wrong start": "\xff\xfe{}", "an open text": `{"a":"`, "an open escape": `{"a":"\u12`, "half a pair": `{"a":"\ud83d\u0041"}`, "an open comment": "{/*", "a wide escape": "{\"a\":\"\\é\"}", "an escape at the end": "{\"a\":\"\\",
		"a huge number": `{"hooks":1e999999,"mcpServers":-1e-999999}`, "a long number": `{"a":` + strings.Repeat("9", 100_000) + `}`, "a text": `"text"`,
		"wrong kinds": `{"hooks":[1],"mcpServers":[{}],"mcp_servers":3,"skills":{"a":[]},"plugins":{"x":1},"extensions":{},"packages":7}`,
	}
	files := []string{
		".claude/settings.json", ".claude.json", ".codex/hooks.json", ".pi/agent/settings.json", ".config/opencode/opencode.jsonc", ".cursor/mcp.json",
		w.ai("config/shared-setup.json"), w.ai("hooks/claude.json"), w.ai("skills/manifest.json"), w.path(".local/share/agent-hub/state.json"),
	}
	for cause, content := range contents {
		for _, file := range files {
			old, err := os.ReadFile(w.path(file))
			w.put(file, content)
			ask(cause + " in " + file)
			w.post("/api/sync/preview", object{})
			w.post("/api/shared/sync", object{})
			w.remove(file)
			if err == nil {
				w.put(file, string(old))
			}
		}
		w.postText("/api/shared/save", content)
		w.postText("/api/project/select", `{"path":`+content+`}`)
		ask(cause + " in a request")
	}
	for cause, content := range map[string]string{
		"deep tables": strings.Repeat("a.", 50_000) + "a = 1\n", "deep lists": "a = " + deep, "deep headers": "[" + strings.Repeat("a.", 50_000) + "a]\n", "an open text": "a = \"", "a wide escape": "a = \"\\é\"\n", "a wrong date": "a = 9999-99-99T99:99:99Z\n",
		"a huge number": "a = 1e999999\nb = 99999999999999999999\n", "wrong kinds": "skills = 1\nmcp_servers = [1]\nplugins = \"x\"\n",
	} {
		w.put(".codex/config.toml", content)
		ask(cause + " in config.toml")
		w.post("/api/sync/preview", object{})
	}
	w.remove(".codex/config.toml")
	for cause, header := range map[string]string{
		"deep lists": "name: " + strings.Repeat("[", 50_000), "deep maps": "a: " + strings.Repeat("{a: ", 50_000), "deep dashes": strings.Repeat("- ", 50_000), "aliases": "a: &a [x, x]\nb: &b [*a, *a]\nc: &c [*b, *b]\nd: [*c, *c]",
		"itself": "a: &a [*a]", "a wrong tag": "name: !!int text", "a zero byte": "name: \x00", "a huge number": "name: 1e999999",
	} {
		w.put(w.ai("skills/example/SKILL.md"), "---\n"+header+"\n---\n")
		ask(cause + " in a skill")
	}
	log := ""
	for _, at := range []string{
		`"1677-09-21T00:12:43.145224193Z"`, `"1677-09-21T23:59:59Z"`, `"2262-04-11T23:47:16.854775807Z"`, `"2262-04-11T00:00:00Z"`, `"9999-12-31T23:59:59Z"`, `"0000-01-01T00:00:00Z"`, `"2026-01-01T00:00:00+99:99"`, `"2026-12-31T23:59:60Z"`,
		"-1", "1e300", "-1e300", "9223372036854775807", "9.3e12", "-9.3e12", "8.9e12", "-8.9e12",
	} {
		log += `{"timestamp":` + at + `,"type":"token_usage_record","ordinal":1e300,"payload":{"response_id":` + at + `,"usage":{"input_tokens":1e308,"output_tokens":1e308,"cached_input_tokens":-1e308}}}` + "\n"
	}
	w.put(codexLog, log+deep+"\n"+objects+"\n")
	w.put(claudeLog, strings.ReplaceAll(log, "token_usage_record", "user"))
	w.stop()
	w.serve()
	ask("strange session logs")
	for _, query := range []string{"from=0000-01-01&to=0000-01-01", "to=9999-12-31", "days=1e300", "days=-1e300", "from=1677-01-01&to=1677-12-01", "from=2261-06-01&to=2262-05-01", "to=0000-01-01&days=366"} {
		w.get("/api/usage?" + query)
		w.get("/?" + query)
		w.get("/?interval=weekly&" + query)
	}
	ask("strange periods")
}
