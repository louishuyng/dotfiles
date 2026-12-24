package agenthub

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func (w *world) git(arguments ...string) {
	w.t.Helper()
	command := exec.Command("/usr/bin/git", append([]string{"-C", filepath.Join(w.base, "upstream"), "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, arguments...)...)
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_DATE=2026-10-01T08:00:00Z", "GIT_COMMITTER_DATE=2026-10-01T08:00:00Z")
	if output, err := command.CombinedOutput(); err != nil {
		w.t.Fatalf("git %v: %v %s", arguments, err, output)
	}
}

func (w *world) commit() {
	w.t.Helper()
	w.git("add", ".")
	w.git("commit", "--quiet", "-m", "change")
}

func (w *world) upstream(name string) string { return filepath.Join(w.base, "upstream", name) }

func (w *world) vendor(native string) {
	for name, content := range map[string]string{
		"plugin.json": `{"version":"2.0.0"}`, "skills/a/SKILL.md": "new a", "skills/b/SKILL.md": "b", "agents/x.md": "x", "agents/run": "#!/bin/sh\n",
		"docs/guide.md": "guide", "docs/assets/logo.svg": "<svg/>", "LICENSE": "license", "README.md": "not vendored",
	} {
		w.put(w.upstream(name), content)
	}
	w.chmod(w.upstream("agents/run"), 0o755)
	w.git("init", "--quiet", "-b", "main")
	w.commit()
	w.git("tag", "v2")
	for name, content := range map[string]string{
		"vendor.json":       `{"name":"demo","title":"Demo","repo":"` + w.upstream("") + `","ref":"main","commit":"old","version":"1.0.0","include":["skills","agents","docs/","LICENSE"],"exclude":["docs/assets"],"skill":"demo","extra":{"kept":[1.50]},"native":` + native + `}`,
		"skills/a/SKILL.md": "old a", "skills/gone/SKILL.md": "gone", "agents/x.md": "x", "docs/guide.md": "guide", "LICENSE": "license",
	} {
		w.put(w.ai("vendor/demo/"+name), content)
	}
}

func TestVendorPreviewAndApply(t *testing.T) {
	compare(t, func(w *world) {
		w.vendor("{}")
		w.serve()
		w.get("/api/vendors")
		plan := w.post("/api/vendors/preview", object{"name": "demo"})
		w.post("/api/vendors/apply", object{"name": "demo", "id": "stale"})
		w.post("/api/vendors/apply", object{"name": "demo", "id": plan.text("id")})
		w.post("/api/vendors/apply", object{"name": "demo", "id": plan.text("id")})
		w.get("/api/vendors")
		w.tree("after the update")
		w.post("/api/vendors/preview", object{"name": "demo", "ref": "v2"})
		w.post("/api/vendors/discard", object{"name": "demo"})
		w.post("/api/vendors/discard", object{"name": "missing"})
		for _, ref := range []string{"nope", "--upload-pack=x", "a..b", "a b", "-c"} {
			w.post("/api/vendors/preview", object{"name": "demo", "ref": ref})
		}
		for _, name := range []string{"../demo", "", "missing", "Demo"} {
			for _, action := range []string{"check", "preview", "apply", "native"} {
				w.post("/api/vendors/"+action, object{"name": name})
			}
		}
	})
}

func TestVendorUpdateFromTheCommandLine(t *testing.T) {
	compare(t, func(w *world) {
		w.vendor("{}")
		w.run("vendor", "update", "demo", "nope")
		w.run("vendor", "update", "demo")
		w.run("vendor", "update", "demo", "v2")
	})
}

func TestVendorPreviewRefusesBadUpstreams(t *testing.T) {
	compare(t, func(w *world) {
		w.vendor("{}")
		w.serve()
		w.must(os.Symlink("/etc/passwd", w.upstream("skills/b/link.md")))
		w.commit()
		w.post("/api/vendors/preview", object{"name": "demo"})
		w.remove(w.upstream("skills/b/link.md"))
		w.put(w.upstream("plugin.json"), "broken")
		w.commit()
		w.refused(func() reply { return w.post("/api/vendors/preview", object{"name": "demo"}) })
		w.remove(w.upstream("plugin.json"))
		w.commit()
		w.post("/api/vendors/preview", object{"name": "demo"})
		w.remove(w.upstream("agents"))
		w.commit()
		w.post("/api/vendors/preview", object{"name": "demo"})
		w.remove(w.upstream(""))
		w.post("/api/vendors/preview", object{"name": "demo"})
		w.post("/api/vendors/check", object{"name": "demo"})
	})
}

func TestVendorCheckRecordsTheUpstreamCommit(t *testing.T) {
	compare(t, func(w *world) {
		w.vendor("{}")
		w.serve()
		w.post("/api/vendors/check", object{"name": "demo"})
		w.get("/api/vendors")
		w.remove(w.upstream(""))
		w.post("/api/vendors/check", object{"name": "demo"})
		w.get("/api/vendors")
		w.put(filepath.Join(w.data, "vendors.json"), "{broken")
		w.refused(func() reply { return w.get("/api/vendors") })
		w.refused(func() reply { return w.post("/api/vendors/check", object{"name": "demo"}) })
	})
}

func TestIncompleteVendorsAreSkipped(t *testing.T) {
	compare(t, func(w *world) {
		w.vendor("{}")
		for name, manifest := range map[string]string{
			"broken": "{", "wrong-name": `{"name":"x","repo":"r","ref":"main","include":["a"]}`, "no-repo": `{"name":"no-repo","ref":"main","include":["a"]}`, "bad-ref": `{"name":"bad-ref","repo":"r","ref":"-x","include":["a"]}`,
			"nothing": `{"name":"nothing","repo":"r","ref":"main","include":[]}`, "typed": `{"name":"typed","repo":"r","ref":"main","include":[1]}`,
		} {
			w.put(w.ai("vendor/"+name+"/vendor.json"), manifest)
		}
		w.mkdir(w.ai("vendor/empty"))
		w.put(w.ai("vendor/file"), "x")
		w.serve()
		w.get("/api/vendors")
		for _, name := range []string{"broken", "wrong-name", "typed", "empty", "bad-ref"} {
			w.post("/api/vendors/preview", object{"name": name})
		}
	})
}

func TestNativeSyncUpdatesOrInstalls(t *testing.T) {
	const native = `{"grok-build":{"id":"demo","source":"https://example.com/demo"},"claude":{"id":"demo@demo","marketplace":"owner/demo"},"other":{"id":"x"}}`
	compare(t, func(w *world) {
		w.vendor(native)
		w.serve()
		w.get("/api/vendors")
		w.post("/api/vendors/native", object{"name": "demo"})
		w.fakes("claude", "grok")
		w.answer("grok plugin list --json", "[]")
		w.answer("fail claude plugin marketplace add owner_demo", "already known")
		w.post("/api/vendors/native", object{"name": "demo"})
		w.put(".claude/plugins/installed_plugins.json", `{"plugins":{"demo@demo":[{"scope":"user","version":"1.0.0","gitCommitSha":"abc"}]}}`)
		w.answer("grok plugin list --json", `[{"name":"other"},{"name":"demo","version":"3"}]`)
		w.get("/api/vendors")
		w.answer("fail claude plugin update demo@demo", "first line\nlast reason\n")
		w.answer("fail grok plugin update demo", "")
		w.post("/api/vendors/native", object{"name": "demo"})
		w.answer("grok plugin list --json", "not json")
		w.get("/api/vendors")
		w.put(".claude/plugins/installed_plugins.json", `{broken`)
		w.get("/api/vendors")
	})
}
