package agenthub

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var (
	navigation = []string{"/", "/agents", "/skills", "/hooks", "/setup", "/plugins", "/instructions"}
	// forbidden is what no page may hold: a script, or a style that the policy blocks.
	forbidden = regexp.MustCompile(`(?i)<script|<style|<iframe|<img src=x|<[a-z]+(\s+[a-z-]+(="[^"]*")?)*\s+(on[a-z]+|style)=|(href|src|action)="\s*(javascript|data):`)
)

// alone starts the new program on a home of its own; the old one has no pages to compare.
func alone(t *testing.T, prepare func(w *world)) *world {
	t.Helper()
	t.Parallel()
	w := newWorld(t, actual, time.Now())
	t.Cleanup(w.wipe)
	w.agents()
	prepare(w)
	w.serve()
	t.Cleanup(w.stop)
	return w
}

type page struct {
	status int
	header http.Header
	body   string
}

func (w *world) fetch(request *http.Request) page {
	w.t.Helper()
	client := http.Client{Timeout: time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	w.must(err)
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	w.must(err)
	return page{response.StatusCode, response.Header, string(body)}
}

func (w *world) ask(method, path string) page {
	w.t.Helper()
	return w.fetch(&http.Request{Method: method, URL: &url.URL{Scheme: "http", Host: w.address(), Opaque: path}, Header: http.Header{}, Host: w.address()})
}

func (w *world) open(path string) page {
	w.t.Helper()
	return w.ask(http.MethodGet, path)
}

func (p page) expect(t *testing.T, name string, status int, texts ...string) {
	t.Helper()
	if p.status != status {
		t.Errorf("%s answered %d, not %d", name, p.status, status)
	}
	for _, text := range texts {
		if !strings.Contains(p.body, text) {
			t.Errorf("%s does not hold %q", name, text)
		}
	}
}

func TestEveryPageAnswers(t *testing.T) {
	w := alone(t, func(w *world) {
		w.put(w.ai("config/shared-setup.json"), sharedExample)
		w.vendor("{}")
	})
	tasks := []string{"/agents/view?id=claude", "/skills/new", "/hooks/hook", "/hooks/hook?id=audit", "/setup/server", "/setup/server?name=local", "/plugins/vendor?name=demo", "/document?id=hooks%3Aclaude"}
	for _, path := range append(tasks, navigation...) {
		answer := w.open(path)
		answer.expect(t, path, http.StatusOK, "<!doctype html>", `aria-current="page"`, "<h1", `name="token"`)
		if found := forbidden.FindString(answer.body); found != "" {
			t.Errorf("%s holds %q", path, found)
		}
		for name, value := range map[string]string{
			"Content-Type": "text/html; charset=utf-8", "Cache-Control": "no-store", "X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "same-origin",
			"Content-Security-Policy": "default-src 'none'; img-src 'self'; style-src 'self'; font-src 'self'; script-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'",
		} {
			if found := answer.header.Get(name); found != value {
				t.Errorf("%s: %s is %q", path, name, found)
			}
		}
		if head := w.ask(http.MethodHead, path); head.status != http.StatusOK || head.body != "" {
			t.Errorf("HEAD %s answered %d with %d bytes", path, head.status, len(head.body))
		}
	}
	for _, path := range []string{"/unknown", "/skills/", "/agents/unknown", "/index.html/x", "/setup/server?name=unknown", "/agents/view?id=unknown"} {
		answer := w.open(path)
		answer.expect(t, path, http.StatusNotFound, "<h1")
		if strings.Contains(answer.body, w.server.token) {
			t.Errorf("%s holds the token", path)
		}
	}
	foreign := w.fetch(&http.Request{Method: http.MethodGet, URL: &url.URL{Scheme: "http", Host: w.address(), Path: "/"}, Header: http.Header{}, Host: "evil.example"})
	if foreign.status != http.StatusForbidden || strings.Contains(foreign.body, w.server.token) {
		t.Errorf("a foreign host got %d", foreign.status)
	}
}

func TestFiltersShowWhatTheyName(t *testing.T) {
	w := alone(t, func(w *world) {
		w.put(w.ai("skills/other/SKILL.md"), skillText("other", ""))
		w.put(codexLog, `{"timestamp":"`+w.ago(1)+`","type":"session_meta","payload":{"id":"codex-session","cwd":"/project"}}`+"\n"+response(w.ago(1), "r", `"input_tokens":12345`))
	})
	w.open("/?days=7&agent=codex").expect(t, "the agent's own page", 200, "codex-session", "12.3K")
	if strings.Contains(w.open("/?days=7&agent=claude").body, "codex-session") {
		t.Error("a filter shows sessions of another agent")
	}
	w.open("/?days=custom&from=2026-12-12&to=2026-12-10").expect(t, "a wrong range", 200, `role="alert"`)
	found := w.open("/skills?q=OTHER&source=all").body
	if !strings.Contains(found, `aria-label="Enable other"`) || strings.Contains(found, `aria-label="Enable example"`) {
		t.Error("the skill search shows the wrong skills")
	}
}

func TestHostileNamesAreEscaped(t *testing.T) {
	const attack = `"><script>alert(1)</script><img src=x onerror=alert(2)>`
	quoted := strings.ReplaceAll(attack, `"`, `\"`)
	w := alone(t, func(w *world) {
		w.vendor("{}")
		w.put(w.ai("vendor/demo/vendor.json"), `{"name":"demo","title":"`+quoted+`","repo":"javascript:alert(1)","ref":"main","commit":"`+quoted+`","version":"`+quoted+`","date":"`+quoted+`","include":["skills"],"skill":"`+quoted+`","native":{}}`)
		w.put(w.ai("skills/hostile/SKILL.md"), "---\nname: hostile\ndescription: '"+attack+"'\n---\n</textarea>"+attack)
		w.put(w.ai("config/shared-setup.json"), `{"servers":{"local":{"type":"stdio","command":"`+quoted+`","enabled":true}},"hooks":[{"id":"h","event":"sessionStart","text":"</pre>`+quoted+`","enabled":true},{"id":"c","event":"stop","command":"`+quoted+`","enabled":true}]}`)
		w.put(".gemini/settings.json", `{"mcpServers":{"`+quoted+`":{"command":"x"}}}`)
		w.put(".claude/plugins/installed_plugins.json", `{"plugins":{"`+quoted+`@m":[{"scope":"user","version":"`+quoted+`"}]}}`)
		w.put(codexLog, `{"timestamp":"`+w.ago(1)+`","type":"session_meta","payload":{"id":"`+quoted+`","cwd":"/`+quoted+`"}}`+"\n"+
			`{"timestamp":"`+w.ago(1)+`","type":"turn_context","payload":{"turn_id":"t","model":"`+quoted+`"}}`+"\n"+response(w.ago(1), "r", `"input_tokens":10`))
		w.mkdir(attack)
	})
	w.send(w.signed("/api/project/select", encode(object{"path": w.path(attack)})))
	id := w.state().find("skills", "name", "hostile").text("documentId")
	escaped := map[string]int{}
	addresses := []string{"/hooks/hook?id=h", "/setup/server?name=local", "/plugins/vendor?name=demo", "/document?id=" + url.QueryEscape(id)}
	for _, path := range append(addresses, navigation...) {
		answer := w.open(path)
		answer.expect(t, path, http.StatusOK)
		if found := forbidden.FindString(answer.body); found != "" {
			t.Errorf("%s holds %q", path, found)
		}
		escaped[path] = strings.Count(answer.body, "&lt;script")
	}
	for _, path := range []string{"/", "/skills", "/hooks", "/setup", "/plugins", "/instructions", "/hooks/hook?id=h", "/setup/server?name=local", "/plugins/vendor?name=demo", addresses[3]} {
		if escaped[path] == 0 {
			t.Errorf("%s does not show the hostile name", path)
		}
	}
	reflected := url.QueryEscape(attack)
	for _, path := range []string{"/skills?source=" + reflected + "&q=" + reflected, "/agents?q=" + reflected, "/plugins?q=" + reflected, "/?agent=" + reflected + "&model=" + reflected + "&from=" + reflected, "/skills/new?back=" + reflected, "/document?id=" + reflected, "/skills?notice=" + reflected} {
		if found := forbidden.FindString(w.open(path).body); found != "" {
			t.Errorf("%s holds %q", path, found)
		}
	}
}

// Text that is not ASCII must not end the server where a page shortens or splits it.
func TestWideTextKeepsTheServerRunning(t *testing.T) {
	const wide = "éééé😀éééé😀éééé"
	w := alone(t, func(w *world) {
		w.vendor("{}")
		w.put(w.ai("vendor/demo/vendor.json"), `{"name":"demo","title":"`+wide+`","repo":"`+wide+`","ref":"main","commit":"`+wide+`","version":"`+wide+`","date":"`+wide+`","include":["skills"],"skill":"`+wide+`","native":{"`+wide+`":{"id":"`+wide+`"}}}`)
		w.put(filepath.Join(w.data, "vendors.json"), `{"demo":{"checkedAt":"`+wide+`","commit":"`+wide+`x"}}`)
		w.put(filepath.Join(w.data, "state.json"), `{"backups":[{"id":"`+wide+`","documentId":"hooks:claude","name":"`+wide+`","createdAt":"`+wide+`"}],"verifiedAt":"`+wide+`"}`)
		w.put(w.ai("config/shared-setup.json"), `{"servers":{},"hooks":[{"id":"h","event":"`+wide+`","text":"`+wide+`","enabled":true}]}`)
		w.put(codexLog, `{"timestamp":"`+w.ago(1)+`","type":"session_meta","payload":{"id":"`+wide+`","cwd":"`+wide+`"}}`+"\n"+response(w.ago(1), "r", `"input_tokens":10`))
	})
	encoded := url.QueryEscape(wide)
	paths := append([]string{"/plugins/vendor?name=demo", "/document?id=hooks%3Aclaude", "/hooks/hook?id=h"}, navigation...)
	for _, name := range []string{"days", "from", "to", "page", "agent", "model", "project", "q", "source", "back", "notice", "id", "name"} {
		for _, page := range navigation {
			paths = append(paths, page+"?"+name+"="+encoded)
		}
	}
	for _, path := range append(paths, "/?page=0", "/?page=99999999999999999999", "/?page=-1", "/?days=0", "/?days=366&interval=weekly", "/?days=1") {
		w.open(path)
		w.open("/api/health").expect(t, "the server after "+path, http.StatusOK)
	}
}

func TestPagesHideWhatTheAPIHides(t *testing.T) {
	w := alone(t, func(w *world) {
		w.put(".claude/settings.json", `{"secret":"do-not-show","hooks":{}}`)
		w.put(".claude.json", `{"private":"do-not-show","mcpServers":{"found":{"type":"http","url":"https://mcp.example.com/mcp","headers":{"Authorization":"do-not-show"}}}}`)
	})
	for _, path := range append([]string{"/document?id=hooks%3Aclaude"}, navigation...) {
		if strings.Contains(w.open(path).body, "do-not-show") {
			t.Errorf("%s shows a private value", path)
		}
	}
}

func TestStaticFilesStayInsideTheirFolder(t *testing.T) {
	w := alone(t, func(w *world) {
		for name, content := range map[string]string{
			"public/hub.css": "css", "public/icons/a.svg": "<svg/>", "public/a.png": "png", "public/a.woff2": "font", "public/a b.txt": "space",
			"secret.txt": "secret", "outside/deep.css": "secret",
		} {
			w.put(w.ai("agent-hub/"+name), content)
		}
		w.link(w.ai("agent-hub/secret.txt"), w.ai("agent-hub/public/link.txt"))
		w.link(w.ai("agent-hub/outside"), w.ai("agent-hub/public/folder"))
		w.must(symlink("icons/a.svg", w.ai("agent-hub/public/inner.svg")))
		w.must(symlink("../../secret.txt", w.ai("agent-hub/public/icons/up.txt")))
		w.must(symlink("loop.css", w.ai("agent-hub/public/loop.css")))
	})
	for path, kind := range map[string]string{"/hub.css": "text/css", "/hub.css?v=1": "text/css", "/icons/a.svg": "image/svg+xml", "/a.png": "image/png", "/a.woff2": "font/woff2", "/a%20b.txt": "", "/inner.svg": "image/svg+xml"} {
		answer := w.open(path)
		if answer.status != http.StatusOK || !strings.HasPrefix(answer.header.Get("Content-Type"), kind) || answer.header.Get("Cache-Control") != "public, max-age=3600" {
			t.Errorf("%s answered %d %v", path, answer.status, answer.header)
		}
	}
	for path, status := range map[string]int{
		"/missing.css": 404, "/icons": 404, "/icons/": 404, "/link.txt": 404, "/folder/deep.css": 404, "/icons/up.txt": 404, "/loop.css": 404, "/index.html": 404,
		"/../secret.txt": 403, "/icons/../../secret.txt": 403, "/%2e%2e/secret.txt": 403, "/a%5c..%5csecret.txt": 404, "/..%2fsecret.txt": 400, "/a%00.css": 403, "/page%zz": 400,
	} {
		if answer := w.open(path); answer.status != status || strings.Contains(answer.body, "secret") {
			t.Errorf("%s answered %d, not %d: %s", path, answer.status, status, answer.body)
		}
	}
	if head := w.ask(http.MethodHead, "/hub.css"); head.status != http.StatusOK || head.body != "" {
		t.Errorf("HEAD answered %d", head.status)
	}
}

func TestPagesWorkWithoutTheirFiles(t *testing.T) {
	w := alone(t, func(w *world) { w.must(os.RemoveAll(w.ai("agent-hub"))) })
	w.open("/").expect(t, "the dashboard", http.StatusOK, "Dashboard")
	w.open("/hub.css").expect(t, "the style", http.StatusNotFound, "error")
	w.open("/../x.css").expect(t, "a path outside", http.StatusForbidden)
}
