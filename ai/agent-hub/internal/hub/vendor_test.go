package hub

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type vendorFixture struct {
	*Vendors
	upstream, demo string
	calls          []string
	t              *testing.T
}

func (f *vendorFixture) git(arguments ...string) string {
	f.t.Helper()
	command := exec.Command("git", append([]string{"-C", f.upstream, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, arguments...)...)
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null")
	return strings.TrimSpace(string(must[[]byte](f.t)(command.Output())))
}

func (f *vendorFixture) commit() {
	f.t.Helper()
	f.git("add", ".")
	f.git("commit", "--quiet", "-m", "change")
}

func newVendorFixture(t *testing.T, native string) *vendorFixture {
	t.Helper()
	home := t.TempDir()
	root := filepath.Join(home, ".dotfiles")
	f := &vendorFixture{Vendors: NewVendors(home, root, filepath.Join(home, "data")), upstream: filepath.Join(home, "upstream"), demo: filepath.Join(root, "ai/vendor/demo"), t: t}
	for name, content := range map[string]string{
		"plugin.json": `{"version":"2.0.0"}`, "skills/a/SKILL.md": "new a", "skills/b/SKILL.md": "b", "agents/x.md": "x",
		"docs/guide.md": "guide", "docs/assets/logo.svg": "<svg/>", "LICENSE": "license", "README.md": "not vendored",
	} {
		put(t, filepath.Join(f.upstream, name), content)
	}
	f.git("init", "--quiet", "-b", "main")
	f.commit()
	for name, content := range map[string]string{
		"vendor.json":       `{"name":"demo","repo":"` + f.upstream + `","ref":"main","commit":"old","version":"1.0.0","include":["skills","agents","docs","LICENSE"],"exclude":["docs/assets"],"skill":"demo","native":` + native + `}`,
		"skills/a/SKILL.md": "old a", "skills/gone/SKILL.md": "gone", "agents/x.md": "x", "docs/guide.md": "guide", "LICENSE": "license",
	} {
		put(t, filepath.Join(f.demo, name), content)
	}
	ok(t, os.MkdirAll(filepath.Join(home, "data"), 0o755))
	f.run = func(timeout time.Duration, command string, arguments ...string) (string, error) {
		if command == "git" {
			return runCommand(timeout, command, arguments...)
		}
		f.calls = append(f.calls, command+" "+strings.Join(arguments, " "))
		if slices.Contains(arguments, "list") {
			return "[]", nil
		}
		return "", nil
	}
	return f
}

func TestRefsRejectOptionsAndTraversal(t *testing.T) {
	for _, ref := range []string{"main", "v0.1.1", "release/2026", "e9e1f06aa4e26e95cd4ed37210a0632202c429e9"} {
		check(t, validRef(ref), "refused %q", ref)
	}
	for _, ref := range []string{"-c", "--upload-pack=x", "a..b", "a b", "", strings.Repeat("x", 129)} {
		check(t, !validRef(ref), "accepted %q", ref)
	}
}

func TestPreviewListsChangesAndApplySwapsTheFolder(t *testing.T) {
	f := newVendorFixture(t, "{}")
	commit := f.git("rev-parse", "HEAD")
	plan := must[VendorPlan](t)(f.Preview("demo", ""))
	check(t, plan.Commit == commit && plan.Version == "2.0.0" && plan.From.Version == "1.0.0", "%+v", plan)
	check(t, slices.Equal(plan.Changes, []VendorChange{{"skills/a/SKILL.md", "changed"}, {"skills/b/SKILL.md", "added"}, {"skills/gone/SKILL.md", "removed"}}), "%+v", plan.Changes)
	_, err := f.Apply("demo", "stale")
	rejects(t, err, "expired")
	must[VendorVersion](t)(f.Apply("demo", plan.ID))
	same(t, text(t, filepath.Join(f.demo, "skills/a/SKILL.md")), "new a")
	for _, gone := range []string{"skills/gone/SKILL.md", "docs/assets/logo.svg", "README.md"} {
		check(t, !exists(filepath.Join(f.demo, gone)), "%s was vendored", gone)
	}
	saved := object(t, filepath.Join(f.demo, "vendor.json"))
	same(t, saved.Get("commit"), commit)
	same(t, saved.Get("ref"), "main")
	same(t, saved.Get("version"), "2.0.0")
	same(t, saved.Get("exclude"), []any{"docs/assets"})
	check(t, slices.Equal(fileNames(f.folder), []string{"demo"}), "%v", fileNames(f.folder))
	_, err = f.Apply("demo", plan.ID)
	rejects(t, err, "expired")
}

func TestPreviewRefusesBadUpstreams(t *testing.T) {
	f := newVendorFixture(t, "{}")
	refuse := func(name, ref, reason string) {
		t.Helper()
		_, err := f.Preview(name, ref)
		rejects(t, err, reason)
	}
	refuse("demo", "nope", "no ref named nope")
	refuse("demo", "--upload-pack=x", "branch, tag, or commit")
	refuse("../demo", "", "Choose a vendored plugin")
	link(t, filepath.Join(f.home, "secret"), filepath.Join(f.upstream, "skills/b/link.md"))
	f.commit()
	refuse("demo", "", "symlink at skills/b/link.md")
	f.git("rm", "--quiet", "-r", "agents")
	f.commit()
	refuse("demo", "", "no longer has agents")
	same(t, text(t, filepath.Join(f.demo, "skills/a/SKILL.md")), "old a")
}

func TestCheckRecordsTheUpstreamCommit(t *testing.T) {
	f := newVendorFixture(t, "{}")
	latest := must[*VendorCheck](t)(f.Check("demo"))
	same(t, latest.Commit, f.git("rev-parse", "HEAD"))
	same(t, must[[]Vendor](t)(f.List())[0].Latest.Commit, latest.Commit)
}

func TestNativeSyncUpdatesOrInstalls(t *testing.T) {
	f := newVendorFixture(t, `{"claude":{"id":"demo@demo","marketplace":"owner/demo"},"grok-build":{"id":"demo","source":"https://example.com/demo"}}`)
	put(t, filepath.Join(f.home, ".claude/plugins/installed_plugins.json"), `{"plugins":{"demo@demo":[{"scope":"user","version":"1.0.0"}]}}`)
	status := must[[]Vendor](t)(f.List())[0].Native
	check(t, status["claude"].Installed && !status["grok-build"].Installed, "%+v", status)
	results := must[[]NativeResult](t)(f.SyncNative("demo"))
	check(t, slices.Equal(results, []NativeResult{{Target: "claude", OK: true, Action: "updated"}, {Target: "grok-build", OK: true, Action: "installed"}}), "%+v", results)
	calls := slices.DeleteFunc(f.calls, func(call string) bool { return strings.Contains(call, "list") })
	check(t, slices.Equal(calls, []string{"claude plugin update demo@demo", "grok plugin install https://example.com/demo --trust"}), "%v", calls)
}
