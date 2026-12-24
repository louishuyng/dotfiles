package hub

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"dotfiles/agent-hub/internal/jsondoc"
)

type client struct {
	*httptest.Server
	hub *Server
	t   *testing.T
}

func serve(t *testing.T, f fixture) client {
	t.Helper()
	hub := must[*Server](t)(NewServer(f.Home, f.Root, f.Data, f.codex))
	web := httptest.NewServer(hub)
	t.Cleanup(func() {
		web.Close()
		hub.Close()
	})
	return client{web, hub, t}
}

func (c client) get(path string) (int, *jsondoc.Object) {
	c.t.Helper()
	return c.send(must[*http.Request](c.t)(http.NewRequest(http.MethodGet, c.URL+path, nil)))
}

func (c client) post(path, body, token string) (int, *jsondoc.Object) {
	c.t.Helper()
	request := must[*http.Request](c.t)(http.NewRequest(http.MethodPost, c.URL+path, strings.NewReader(body)))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", c.URL)
	request.Header.Set("X-Agent-Hub-Token", token)
	return c.send(request)
}

func (c client) send(request *http.Request) (int, *jsondoc.Object) {
	c.t.Helper()
	response := must[*http.Response](c.t)(http.DefaultClient.Do(request))
	defer response.Body.Close()
	content := must[[]byte](c.t)(io.ReadAll(response.Body))
	return response.StatusCode, must[*jsondoc.Object](c.t)(jsondoc.ParseObject(string(content)))
}

func TestMutationsNeedALocalOriginAndToken(t *testing.T) {
	server := &Server{token: "abcd"}
	check(t, allowedHost("agent-hub.localhost:1355") && allowedHost("[::1]:80"), "local host refused")
	check(t, !allowedHost("evil.example") && !allowedHost("agent-hub.localhost.evil.example"), "foreign host accepted")
	for _, attempt := range []struct {
		host, origin, token string
		want                bool
	}{
		{"agent-hub.localhost:1355", "http://agent-hub.localhost:1355", "abcd", true},
		{"agent-hub.localhost:1355", "https://evil.example", "abcd", false},
		{"agent-hub.localhost:1355", "", "abcd", false},
		{"agent-hub.localhost:1355", "http://agent-hub.localhost:1355", "", false},
		{"evil.example", "http://evil.example", "abcd", false},
	} {
		request := httptest.NewRequest(http.MethodPost, "/api/shared/sync", nil)
		request.Host = attempt.host
		request.Header.Set("Origin", attempt.origin)
		request.Header.Set("X-Agent-Hub-Token", attempt.token)
		check(t, server.authorized(request) == attempt.want, "%+v", attempt)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/state", nil)
	request.Host = "evil.example"
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	check(t, response.Code == http.StatusForbidden, "rebinding answered %d", response.Code)
}

func TestAPIServesInventoryAndBlocksUnauthorizedWrites(t *testing.T) {
	f := newFixture(t)
	web := serve(t, f)
	status, state := web.get("/api/state")
	check(t, status == 200 && len(state.Array("skills")) == 1, "%d %s", status, jsondoc.Stringify(state.Get("skills")))
	hasGrok := false
	for _, item := range state.Array("tools") {
		tool := item.(*jsondoc.Object)
		hasGrok = hasGrok || tool.String("id") == "grok" && tool.String("subscription") == "SuperGrok"
	}
	check(t, hasGrok, "no SuperGrok entry")
	for _, list := range []string{"plugins", "documents", "hooks", "warnings", "backups"} {
		check(t, isArray(state.Get(list)), "%s is not a list", list)
	}
	const body = `{"name":"new-skill","description":"Useful","content":"Do this."}`
	status, _ = web.post("/api/skills/create", body, "")
	check(t, status == 403, "unauthorized write answered %d", status)
	status, reply := web.post("/api/skills/create", body, state.String("token"))
	check(t, status == 200, "%d %s", status, jsondoc.Stringify(reply))
	check(t, strings.Contains(text(t, f.ai("skills/new-skill/SKILL.md")), "Do this."), "skill not written")
	status, _ = web.post("/api/unknown", "{}", state.String("token"))
	check(t, status == 404, "unknown action answered %d", status)
	status, _ = web.post("/api/project/select", "[]", state.String("token"))
	check(t, status == 400, "a list body answered %d", status)
}

func TestInvalidGlobalSourceKeepsThePageAvailable(t *testing.T) {
	f := newFixture(t)
	put(t, f.ai("hooks/claude.json"), "broken JSON")
	web := serve(t, f)
	_, state := web.get("/api/state")
	check(t, state.String("token") != "", "no token")
	check(t, strings.Contains(jsondoc.Stringify(state.Get("warnings")), "Global configuration:"), "%s", jsondoc.Stringify(state.Get("warnings")))
	_, doc := web.get("/api/document?id=hooks:claude")
	same(t, doc.Get("content"), "broken JSON")
}

func TestSharedAPIRejectsStaleSaves(t *testing.T) {
	f := newFixture(t)
	ok(t, os.MkdirAll(f.ai("config"), 0o755))
	ok(t, os.MkdirAll(f.home(".cursor"), 0o755))
	web := serve(t, f)
	_, state := web.get("/api/shared")
	payload := `{"value":` + sharedExample + `,"revision":"` + state.String("revision") + `"}`
	status, _ := web.post("/api/shared/save", payload, "")
	check(t, status == 403, "unauthorized save answered %d", status)
	status, reply := web.post("/api/shared/save", payload, web.hub.token)
	check(t, status == 200, "%d %s", status, jsondoc.Stringify(reply))
	same(t, object(t, f.home(".cursor/mcp.json")).Object("mcpServers").Object("local").Get("command"), "node")
	status, _ = web.post("/api/shared/save", payload, web.hub.token)
	check(t, status == 400, "stale save answered %d", status)
}

func TestStaticFilesStayInsideTheBuild(t *testing.T) {
	f := newFixture(t)
	put(t, f.ai("agent-hub/dist/index.html"), "page")
	put(t, f.ai("agent-hub/dist/assets/app.js"), "script")
	put(t, f.ai("agent-hub/secret.txt"), "secret")
	link(t, f.ai("agent-hub/secret.txt"), f.ai("agent-hub/dist/link.txt"))
	hub := must[*Server](t)(NewServer(f.Home, f.Root, f.Data, f.codex))
	for _, expected := range []struct {
		path   string
		status int
		kind   string
		body   string
	}{
		{"/", 200, "text/html; charset=utf-8", "page"},
		{"/usage", 200, "text/html; charset=utf-8", "page"},
		{"/assets", 200, "text/html; charset=utf-8", "page"},
		{"/assets/app.js", 200, "application/javascript", "script"},
		{"/missing.js", 404, "application/json; charset=utf-8", ""},
		{"/../secret.txt", 403, "application/json; charset=utf-8", ""},
		{"/link.txt", 404, "application/json; charset=utf-8", ""},
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.URL.Path = expected.path
		request.Host = "localhost"
		response := httptest.NewRecorder()
		hub.ServeHTTP(response, request)
		check(t, response.Code == expected.status, "%s answered %d", expected.path, response.Code)
		check(t, response.Header().Get("Content-Type") == expected.kind, "%s is %s", expected.path, response.Header().Get("Content-Type"))
		check(t, expected.body == "" || response.Body.String() == expected.body, "%s returned %q", expected.path, response.Body)
		check(t, response.Header().Get("X-Frame-Options") == "DENY", "%s lacks security headers", expected.path)
	}
}
