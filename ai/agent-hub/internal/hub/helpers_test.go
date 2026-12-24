package hub

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dotfiles/agent-hub/internal/jsondoc"
)

func TestMain(m *testing.M) {
	if log := os.Getenv("FAKE_CODEX_LOG"); log != "" {
		serveFakeCodex(log)
		return
	}
	os.Exit(m.Run())
}

func must[T any](t *testing.T) func(T, error) T {
	return func(value T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func check(t *testing.T, condition bool, format string, args ...any) {
	t.Helper()
	if !condition {
		t.Errorf(format, args...)
	}
}

func rejects(t *testing.T, err error, text string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), text) {
		t.Fatalf("got error %v, want one with %q", err, text)
	}
}

func same(t *testing.T, got, want any) {
	t.Helper()
	if !jsondoc.Equal(got, want) {
		t.Fatalf("got  %s\nwant %s", jsondoc.Stringify(got), jsondoc.Stringify(want))
	}
}

func parse(t *testing.T, text string) any {
	t.Helper()
	return must[any](t)(jsondoc.Parse(text))
}

func put(t *testing.T, path, content string) {
	t.Helper()
	ok(t, os.MkdirAll(filepath.Dir(path), 0o755))
	ok(t, os.WriteFile(path, []byte(content), 0o644))
}

func text(t *testing.T, path string) string {
	t.Helper()
	return string(must[[]byte](t)(os.ReadFile(path)))
}

func object(t *testing.T, path string) *jsondoc.Object {
	t.Helper()
	return must[*jsondoc.Object](t)(jsondoc.ParseObject(text(t, path)))
}

func link(t *testing.T, target, path string) {
	t.Helper()
	ok(t, os.MkdirAll(filepath.Dir(path), 0o755))
	ok(t, os.Symlink(target, path))
}

func skillText(name, body string) string {
	return "---\nname: " + name + "\ndescription: Example skill\n---\n" + body
}

// fakeCodex lists skills held in memory and applies preferences to them.
type fakeCodex struct {
	skills      []NativeSkill
	preferences []SkillPreference
	failure     error
}

func (f *fakeCodex) Catalogue(includeSkills bool) (Catalogue, error) {
	if !includeSkills {
		return Catalogue{}, f.failure
	}
	return Catalogue{Skills: slices.Clone(f.skills)}, f.failure
}

func (f *fakeCodex) SetLibrarySkills(preferences []SkillPreference) error {
	f.preferences = preferences
	for i, skill := range f.skills {
		if enabled, found := f.preference(skill.Path); found {
			f.skills[i].Enabled = enabled
		}
	}
	return nil
}

func (f *fakeCodex) preference(path string) (enabled, found bool) {
	at := slices.IndexFunc(f.preferences, func(p SkillPreference) bool { return p.Path == path })
	return at >= 0 && f.preferences[at].Enabled, at >= 0
}

func (f *fakeCodex) SetPlugin(string, bool) error { return nil }
func (f *fakeCodex) Close()                       {}

type fixture struct {
	*Config
	codex *fakeCodex
	t     *testing.T
}

// newFixture builds a home folder with one shared skill.
func newFixture(t *testing.T) fixture {
	t.Helper()
	home := must[string](t)(filepath.EvalSymlinks(t.TempDir()))
	root := filepath.Join(home, ".dotfiles")
	skill := filepath.Join(root, "ai/skills/example/SKILL.md")
	put(t, skill, skillText("example", ""))
	for _, folder := range []string{".codex", ".claude", ".config/opencode"} {
		ok(t, os.MkdirAll(filepath.Join(home, folder), 0o755))
	}
	codex := &fakeCodex{skills: []NativeSkill{{Name: "example", Path: skill, Enabled: true}}}
	config := must[*Config](t)(NewConfig(home, root, filepath.Join(home, ".local/share/agent-hub"), codex))
	must[State](t)(config.Inventory())
	return fixture{config, codex, t}
}

func (f fixture) sync() {
	f.t.Helper()
	plan := must[SyncPlan](f.t)(f.SyncPreview())
	must[int](f.t)(f.SyncApply(plan.Revision))
}

func (f fixture) state() State {
	f.t.Helper()
	return must[State](f.t)(f.Inventory())
}

func (f fixture) saved() *jsondoc.Object {
	f.t.Helper()
	return must[*jsondoc.Object](f.t)(f.readState())
}

func (f fixture) document(id string) Content {
	f.t.Helper()
	return must[Content](f.t)(f.ReadDocument(id))
}

func (f fixture) check(target string) Check {
	f.t.Helper()
	checks := f.state().Sync.Checks
	at := slices.IndexFunc(checks, func(c Check) bool { return c.Target == target })
	if at < 0 {
		f.t.Fatalf("no check for %s", target)
	}
	return checks[at]
}

func (f fixture) skillID(name string) string {
	f.t.Helper()
	skills := f.state().Skills
	return skills[slices.IndexFunc(skills, func(s Skill) bool { return s.Name == name })].ID
}

func contains(items []string, part string) bool {
	return slices.ContainsFunc(items, func(item string) bool { return strings.Contains(item, part) })
}

func marshal(value any) ([]byte, error) { return json.Marshal(value) }
