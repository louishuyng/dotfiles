package agenthub

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

const formType = "application/x-www-form-urlencoded"

func (w *world) form(path string, fields url.Values) attempt {
	fields.Set("token", w.server.token)
	a := w.signed(path, fields.Encode())
	a.token, a.kind = "", formType
	return a
}

func (w *world) submit(a attempt) page {
	w.t.Helper()
	request, err := http.NewRequest(http.MethodPost, "http://"+w.address()+a.path, strings.NewReader(a.body))
	w.must(err)
	request.Host = a.host
	for name, value := range map[string]string{"Origin": a.origin, "Content-Type": a.kind, "X-Agent-Hub-Token": a.token} {
		if value != "" {
			request.Header.Set(name, value)
		}
	}
	return w.fetch(request)
}

// done submits a form, expects a redirect, and returns where it leads and the page there.
func (w *world) done(path string, fields url.Values) (string, page) {
	w.t.Helper()
	answer := w.submit(w.form(path, fields))
	place := answer.header.Get("Location")
	if answer.status != http.StatusSeeOther || !strings.HasPrefix(place, "/") || strings.HasPrefix(place, "//") {
		w.t.Fatalf("%s answered %d to %q: %s", path, answer.status, place, message(answer.body))
	}
	if strings.Contains(place, w.server.token) {
		w.t.Errorf("%s puts the token in an address", path)
	}
	address, _, _ := strings.Cut(place, "#")
	return place, w.open(address)
}

var alertText = regexp.MustCompile(`(?s)role="alert">.*?</(div|p)>`)

func message(body string) string { return alertText.FindString(body) }

func (w *world) revision(id string) string {
	w.t.Helper()
	return w.document(id).text("revision")
}

func TestFormsNeedALocalOriginAndTheToken(t *testing.T) {
	w := alone(t, func(*world) {})
	fields := url.Values{"name": {"refused"}, "description": {"d"}, "content": {"c"}}
	valid := w.form("/skills/create", fields)
	withoutToken := url.Values{"name": {"refused"}, "description": {"d"}, "content": {"c"}}.Encode()
	for name, change := range map[string]func(*attempt){
		"no origin":             func(a *attempt) { a.origin = "" },
		"origin null":           func(a *attempt) { a.origin = "null" },
		"a foreign origin":      func(a *attempt) { a.origin = "https://evil.example" },
		"another port":          func(a *attempt) { a.origin = "http://127.0.0.1:1" },
		"a foreign host":        func(a *attempt) { a.host, a.origin = "evil.example", "http://evil.example" },
		"no token":              func(a *attempt) { a.body = withoutToken },
		"an empty token":        func(a *attempt) { a.body = withoutToken + "&token=" },
		"a short token":         func(a *attempt) { a.body = withoutToken + "&token=" + w.server.token[:63] },
		"a token in capitals":   func(a *attempt) { a.body = withoutToken + "&token=" + strings.ToUpper(w.server.token) },
		"a wrong first token":   func(a *attempt) { a.body = "token=x&" + a.body },
		"a token in the query":  func(a *attempt) { a.path += "?token=" + w.server.token; a.body = withoutToken },
		"a token in the header": func(a *attempt) { a.token = w.server.token; a.body = withoutToken },
	} {
		refused := valid
		change(&refused)
		answer := w.submit(refused)
		if answer.status != http.StatusForbidden || strings.Contains(answer.body, w.server.token) {
			t.Errorf("%s answered %d", name, answer.status)
		}
	}
	for name, change := range map[string]func(*attempt){
		"JSON":       func(a *attempt) { a.kind, a.body = "application/json", newSkill },
		"plain text": func(a *attempt) { a.kind = "text/plain" },
		"no type":    func(a *attempt) { a.kind = "" },
		"3 MB":       func(a *attempt) { a.body += "&pad=" + strings.Repeat("x", 3<<20) },
	} {
		refused := valid
		change(&refused)
		if answer := w.submit(refused); answer.status != http.StatusBadRequest {
			t.Errorf("%s answered %d", name, answer.status)
		}
	}
	for _, path := range []string{"/", "/skills", "/skills/unknown", "/document", "/api/skills/create/"} {
		if answer := w.submit(w.form(path, fields)); answer.status < 400 {
			t.Errorf("a form for %s answered %d", path, answer.status)
		}
	}
	if skill := w.state().find("skills", "name", "refused"); skill.text("name") != "" {
		t.Error("a refused form created a skill")
	}
	w.done("/skills/create", fields)
	if skill := w.state().find("skills", "name", "refused"); skill.text("name") == "" {
		t.Error("an accepted form did not create its skill")
	}
}

func TestADocumentIsReviewedAndSaved(t *testing.T) {
	const name = ".dotfiles/ai/skills/example/SKILL.md"
	w := alone(t, func(w *world) { w.put(name, strings.ReplaceAll(skillText("example", "one\ntwo\n"), "\n", "\r\n")) })
	id := w.state().find("skills", "name", "example").text("documentId")
	old, revision := w.text(name), w.revision(id)
	text := strings.ReplaceAll(old, "two", "<b>three</b>")
	fields := url.Values{"id": {id}, "revision": {revision}, "content": {text}, "back": {"/skills?q=example"}}
	review := w.submit(w.form("/document/review", fields))
	review.expect(t, "the review", http.StatusOK, "&lt;b&gt;three&lt;/b&gt;", "Added:", "Removed:", revision)
	if w.text(name) != old {
		t.Fatal("a review changed the file")
	}
	place, saved := w.done("/document/save", fields)
	saved.expect(t, "the saved document", http.StatusOK, "Saved. The previous version is kept as a backup.")
	if found := w.text(name); found != text {
		t.Errorf("the file holds %q", found)
	}
	if again := w.open(place); strings.Contains(again.body, "Saved. The previous") {
		t.Error("the message appears twice")
	}
	backup := w.state().text("backups", 0, "id")
	w.done("/document/restore", url.Values{"id": {id}, "backup": {backup}, "revision": {w.revision(id)}})
	if w.text(name) != old {
		t.Error("the backup was not restored")
	}
}

func TestAStaleDraftIsRefusedAndKept(t *testing.T) {
	const name = ".dotfiles/ai/skills/example/SKILL.md"
	w := alone(t, func(*world) {})
	id := w.state().find("skills", "name", "example").text("documentId")
	fields := url.Values{"id": {id}, "revision": {w.revision(id)}, "content": {skillText("example", "mine")}}
	w.submit(w.form("/document/review", fields)).expect(t, "the review", http.StatusOK)
	w.put(name, skillText("example", "elsewhere"))
	for _, path := range []string{"/document/save", "/document/review", "/document/edit"} {
		answer := w.submit(w.form(path, fields))
		answer.expect(t, path, map[bool]int{true: 400, false: 200}[path == "/document/save"], `role="alert"`, "changed outside", "mine", fields.Get("revision"))
	}
	if !strings.Contains(w.text(name), "elsewhere") {
		t.Error("a stale draft replaced the file")
	}
}

func TestAFileThatAFormWouldChangeIsReadOnly(t *testing.T) {
	const name, content = ".dotfiles/ai/skills/example/SKILL.md", "---\nname: example\ndescription: d\n---\r\nmixed\n"
	w := alone(t, func(w *world) { w.put(name, content) })
	id := w.state().find("skills", "name", "example").text("documentId")
	w.open("/document?id="+url.QueryEscape(id)).expect(t, "the editor", http.StatusOK, "Read only", "readonly")
	w.submit(w.form("/document/save", url.Values{"id": {id}, "revision": {w.revision(id)}, "content": {"x"}})).expect(t, "the save", http.StatusBadRequest)
	if w.text(name) != content {
		t.Error("the file changed")
	}
}

func TestTheSharedSetupIsEditedThroughForms(t *testing.T) {
	setup := func(w *world) string { return w.text(w.ai("config/shared-setup.json")) }
	w := alone(t, func(w *world) { w.put(w.ai("config/shared-setup.json"), sharedExample) })
	revision := func() string { return w.get("/api/shared").text("revision") }
	stale := revision()
	server := url.Values{"change": {"server"}, "revision": {stale}, "original": {""}, "name": {"extra"}, "draft": {`{"type":"http","url":"https://extra.example/mcp","enabled":true}`}, "back": {"/setup"}}
	w.submit(w.form("/setup/review", server)).expect(t, "the review", http.StatusOK, "extra.example")
	if strings.Contains(setup(w), "extra") {
		t.Fatal("a review changed the setup")
	}
	place, saved := w.done("/setup/save", server)
	saved.expect(t, "the servers", http.StatusOK, `id="server-extra"`, "Shared setup saved and synced.")
	if !strings.HasSuffix(place, "#server-extra") || !strings.Contains(setup(w), "extra.example") {
		t.Errorf("the server was not saved: %s", place)
	}
	server.Set("name", "late")
	w.submit(w.form("/setup/save", server)).expect(t, "a stale save", http.StatusBadRequest, `role="alert"`, `value="late"`, stale)
	server.Set("draft", `{"type":`)
	server.Set("revision", revision())
	w.submit(w.form("/setup/review", server)).expect(t, "broken JSON", http.StatusBadRequest, "Fix the JSON", "{&quot;type&quot;:")
	w.done("/setup/save", url.Values{"change": {"hook-toggle"}, "revision": {revision()}, "disable": {"audit"}, "back": {"/hooks"}})
	w.done("/setup/save", url.Values{"change": {"server-remove"}, "revision": {revision()}, "id": {"extra"}, "back": {"/setup"}})
	if text := setup(w); strings.Contains(text, "extra") || strings.Contains(text, "late") || w.isHookOn("audit") {
		t.Errorf("the setup is %s", text)
	}
}

func (w *world) isHookOn(id string) bool {
	hooks, _ := w.get("/api/shared").at("value", "hooks").([]any)
	for _, item := range hooks {
		if hook, ok := item.(object); ok && hook["id"] == id {
			return hook["enabled"] == true
		}
	}
	return false
}

func TestARefusedFormKeepsWhatWasTyped(t *testing.T) {
	w := alone(t, func(w *world) { w.vendor("{}") })
	w.submit(w.form("/skills/create", url.Values{"name": {"example"}, "description": {`a "b"`}, "content": {"\n\nkept <text>"}})).
		expect(t, "a second skill", http.StatusBadRequest, `role="alert"`, `value="a &quot;b&quot;"`, "\n\n\nkept &lt;text&gt;")
	w.submit(w.form("/instructions/project", url.Values{"path": {"relative/<x>"}})).expect(t, "a relative project", http.StatusBadRequest, `role="alert"`, "relative/&lt;x&gt;")
	w.submit(w.form("/plugins/vendor/preview", url.Values{"vendor": {"demo"}, "ref": {"nope"}})).expect(t, "an unknown ref", http.StatusBadRequest, `role="alert"`, `value="nope"`)
	w.submit(w.form("/plugins/vendor/apply", url.Values{"vendor": {"demo"}, "plan": {"stale"}, "ref": {"main"}})).expect(t, "a stale plan", http.StatusBadRequest, `role="alert"`)
}

func TestSkillsVendorsAndSyncThroughForms(t *testing.T) {
	w := alone(t, func(w *world) { w.vendor("{}") })
	preview := w.submit(w.form("/skills/sync", url.Values{"back": {"/skills"}}))
	preview.expect(t, "the sync preview", http.StatusOK, "Apply sync")
	revision := regexp.MustCompile(`name="revision" value="([^"]+)"`).FindStringSubmatch(preview.body)[1]
	w.done("/skills/sync/apply", url.Values{"revision": {revision}})
	id := w.state().find("skills", "name", "example").text("id")
	place, _ := w.done("/skills/toggle", url.Values{"disable": {id}, "back": {"/skills?disabled=1"}})
	if !strings.HasPrefix(place, "/skills?disabled=1&notice=") || !strings.HasSuffix(place, "#skill-"+url.PathEscape(id)) {
		t.Errorf("a toggle leads to %s", place)
	}
	if enabled := w.state().find("skills", "name", "example").at("enabled"); enabled != false {
		t.Errorf("the skill is %v", enabled)
	}
	plan := w.submit(w.form("/plugins/vendor/preview", url.Values{"vendor": {"demo"}, "ref": {"main"}}))
	plan.expect(t, "the vendor preview", http.StatusOK, "skills/gone/SKILL.md", "Apply update")
	planned := regexp.MustCompile(`name="plan" value="([^"]+)"`).FindStringSubmatch(plan.body)[1]
	w.done("/plugins/vendor/apply", url.Values{"vendor": {"demo"}, "plan": {planned}, "ref": {"main"}})
	if found := w.text(w.ai("vendor/demo/skills/a/SKILL.md")); found != "new a" {
		t.Errorf("the vendored file holds %q", found)
	}
}

func TestFormsReturnOnlyToPagesOfTheHub(t *testing.T) {
	w := alone(t, func(*world) {})
	for back, place := range map[string]string{
		"/skills?q=a": "/skills?q=a", "": "/", "//evil.example": "/", "https://evil.example": "/", `/\evil.example`: "/", "/skills\r\nSet-Cookie: a=b": "/", "/api/state": "/",
	} {
		answer := w.submit(w.form("/theme", url.Values{"theme": {"dark"}, "back": {back}}))
		if found := answer.header.Get("Location"); answer.status != http.StatusSeeOther || found != place {
			t.Errorf("%q leads to %d %q", back, answer.status, found)
		}
		if cookie := answer.header.Values("Set-Cookie"); len(cookie) != 1 || !strings.HasPrefix(cookie[0], "agent-hub-theme=dark;") || !strings.Contains(cookie[0], "HttpOnly") || !strings.Contains(cookie[0], "SameSite=Strict") {
			t.Errorf("the cookie is %q", cookie)
		}
	}
	w.submit(w.form("/theme", url.Values{"theme": {`dark" x="`}})).expect(t, "an unknown theme", http.StatusBadRequest)
	request, _ := http.NewRequest(http.MethodGet, "http://"+w.address()+"/", nil)
	request.Header.Set("Cookie", "agent-hub-theme=dark")
	w.fetch(request).expect(t, "the dark page", http.StatusOK, `data-theme="dark"`)
	request.Header.Set("Cookie", `agent-hub-theme=x"y`)
	if strings.Contains(w.fetch(request).body, "data-theme") {
		t.Error("an unknown theme reaches the page")
	}
}
