package agenthub

import (
	"net/http"
	"strings"
	"testing"
)

// allowance is one place where the new program is meant to answer differently.
type allowance struct{ reason, expected, actual string }

// differs allows one difference in the transcript. Everything around it is still compared.
func (w *world) differs(reason, expected, actual string) {
	w.allowed = append(w.allowed, allowance{reason, expected, actual})
}

// allow hides the allowed differences and reports an allowance that nothing needs.
func (w *world) allow(lines []string) []string {
	w.t.Helper()
	text := strings.Join(lines, "\n")
	for _, a := range w.allowed {
		if !strings.Contains(text, a.expected) && !strings.Contains(text, a.actual) {
			w.t.Errorf("%s: no difference to allow: %s", w.binary, a.reason)
		}
		for _, variant := range []string{a.expected, a.actual} {
			text = strings.ReplaceAll(text, variant, "<"+a.reason+">")
		}
	}
	return strings.Split(text, "\n")
}

// refusedEarly sends a request that the web server of the new program may refuse by itself, before
// Agent Hub sees it. Both programs must refuse it; status and text may differ.
func (w *world) refusedEarly(a attempt) {
	w.t.Helper()
	w.record("%s %s host %s", a.method, a.path, a.host)
	status := w.quietly(func() reply { return w.send(a) }).status
	if status < 400 || status > 499 {
		w.record("was accepted with %d", status)
		return
	}
	w.record("refused")
}

// Bytes that are not UTF-8 text cannot be kept by the new program, so it must refuse the file
// and leave every byte alone.
func TestBytesThatAreNotTextAreLeftAlone(t *testing.T) {
	if expected == actual {
		t.Skip("only the new program refuses these files")
	}
	t.Parallel()
	w := newWorld(t, actual, fixtureTime)
	defer w.wipe()
	const settings, setup = "{\"a\":\"\xff\"}", "{\"hooks\":[{\"id\":\"adhd\",\"text\":\"\xff\",\"enabled\":true}]}"
	w.serve()
	defer w.stop()
	revision := w.document("hooks:claude").text("revision")
	w.put(".claude/settings.json", settings)
	w.remove(w.ai("hooks/claude.json"))
	for _, body := range []object{{"id": "hooks:claude", "content": "{}", "revision": revision}, {"id": "hooks:claude", "content": "{}", "revision": ""}} {
		if answer := w.post("/api/document/save", body); answer.status != http.StatusBadRequest {
			t.Errorf("a save over a file that is not text answered %d", answer.status)
		}
	}
	w.sync()
	if found := w.text(".claude/settings.json"); found != settings {
		t.Errorf("the settings became %q", found)
	}
	w.put(w.ai("config/shared-setup.json"), setup)
	if output := w.run("hook", "claude", "adhd", "SessionStart"); output != "" {
		t.Errorf("a hook printed %q from a file that is not text", output)
	}
	w.share("{}")
	if found := w.text(w.ai("config/shared-setup.json")); found != setup {
		t.Errorf("the shared setup became %q", found)
	}
}

// The web server refuses an encoded slash inside a path, although it could name a page file, and a
// broken escape in a query.
func TestUnclearAddressesAreRefused(t *testing.T) {
	if expected == actual {
		t.Skip("only the new program refuses these paths")
	}
	t.Parallel()
	w := newWorld(t, actual, fixtureTime)
	defer w.wipe()
	w.put(w.ai("agent-hub/dist/assets/app.js"), "script")
	w.serve()
	defer w.stop()
	for _, path := range []string{"/assets%2Fapp.js", "/api/usage?days=%zz&to=2026-10-14"} {
		if answer := w.get(path); answer.status != http.StatusBadRequest {
			t.Errorf("%s answered %d", path, answer.status)
		}
	}
}
