package hub

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dotfiles/agent-hub/internal/jsondoc"
)

func TestProjectionEditsPreserveUnrelatedSettings(t *testing.T) {
	f := newFixture(t)
	settings := f.home(".claude/settings.json")
	put(t, settings, "{ // preserve\n\"secret\":\"do-not-return\", \"hooks\": {}}")
	doc := f.document("hooks:claude")
	check(t, !strings.Contains(doc.Content, "do-not-return"), "content leaks a private field")
	must[Content](t)(f.SaveDocument(doc.ID, `{"Stop":[]}`, doc.Revision))
	check(t, strings.Contains(text(t, settings), "// preserve"), "comment lost")
	same(t, object(t, settings).Get("secret"), "do-not-return")
	_, err := f.SaveDocument(doc.ID, "{}", doc.Revision)
	rejects(t, err, "changed outside")

	backup := f.state().Backups[0].(*jsondoc.Object).String("id")
	must[Content](t)(f.Restore(backup, f.document(doc.ID).Revision))
	same(t, object(t, settings).Get("hooks"), parse(t, "{}"))
}

func TestSymlinkedParentCannotEscapeProject(t *testing.T) {
	f := newFixture(t)
	project := f.home("project")
	ok(t, os.Mkdir(project, 0o755))
	ok(t, os.Mkdir(f.home("outside"), 0o755))
	link(t, f.home("outside"), filepath.Join(project, ".github"))
	ok(t, f.SelectProject(project))
	documents := f.state().Documents
	at := slices.IndexFunc(documents, func(d Document) bool { return strings.HasPrefix(d.ID, "project:") && d.Tool == "copilot" })
	_, err := f.ReadDocument(documents[at].ID)
	rejects(t, err, "outside the selected")
	rejects(t, f.CreateSkill("../outside", "bad", "bad"), "skill name")
}

func TestPluginTogglesKeepSymlinksAndConcealSource(t *testing.T) {
	f := newFixture(t)
	source := filepath.Join(f.Root, "claude.json")
	live := f.home(".claude/settings.json")
	put(t, source, `{"enabledPlugins":{},"private":"secret"}`)
	link(t, source, live)
	put(t, f.home(".claude/plugins/installed_plugins.json"), ` {"plugins":{"test@market":[{"scope":"user"}]}}`)
	ok(t, f.TogglePlugin("claude", "test@market", false))
	same(t, must[string](t)(os.Readlink(live)), source)
	same(t, object(t, source).Object("enabledPlugins").Get("test@market"), false)

	put(t, f.home(".codex/config.toml"), "token = \"FAKE-PRIVATE-TOKEN\"\n[plugins\n")
	_, err := f.ReadDocument("native:codex")
	rejects(t, err, "syntax is invalid")
	check(t, !strings.Contains(err.Error(), "FAKE-PRIVATE-TOKEN"), "error quotes the file")
}

func TestOpenCodePluginCanBeDisabledAndRestored(t *testing.T) {
	f := newFixture(t)
	settings := f.home(".config/opencode/opencode.jsonc")
	put(t, settings, `{"plugins":["first",{"package":"second","options":{"a":1}}]}`)
	ok(t, f.TogglePlugin("opencode", "second", false))
	same(t, object(t, settings).Get("plugins"), parse(t, `["first"]`))
	ok(t, f.TogglePlugin("opencode", "second", true))
	same(t, object(t, settings).Get("plugins"), parse(t, `["first",{"package":"second","options":{"a":1}}]`))
	same(t, f.saved().Get("disabledOpenCode"), parse(t, "{}"))
}

func TestPiProjectionConcealsFieldsAndEditsInvalidateAudit(t *testing.T) {
	f := newFixture(t)
	put(t, f.home(".pi/agent/settings.json"), ` {"skills":[],"private":"FAKE-PRIVATE"}`)
	f.state()
	check(t, !strings.Contains(f.document("native:pi").Content, "FAKE-PRIVATE"), "content leaks a private field")
	f.sync()
	f.state()
	check(t, !f.auditTime.IsZero(), "inventory did not audit")
	doc := f.document("native:opencode-skills")
	must[Content](t)(f.SaveDocument(doc.ID, `["additional-root"]`, doc.Revision))
	check(t, f.auditTime.IsZero(), "edit kept a stale audit")
	openCode := f.check("opencode")
	same(t, openCode.Status, "synced")
	check(t, contains(openCode.Notes, "Additional OpenCode"), "notes: %v", openCode.Notes)
}

func TestPackageProjectionsReconcileWithoutReplacingOtherSettings(t *testing.T) {
	const existing = `{"source":"npm:existing-extension","extensions":["./index.ts"],"skills":[]}`
	const packages = `[` + existing + `,{"source":"npm:@plannotator/pi-extension@0.28.23","skills":[]}]`
	const dependencies = `{"existing-plugin":"1.2.3","@plannotator/pi-extension":"0.28.23"}`
	f := newFixture(t)
	pi := f.home(".pi/agent/settings.json")
	omp := f.home(".omp/plugins/package.json")
	put(t, pi, `{"packages":[`+existing+`],"extensions":["shared.ts"],"skills":["shared-skills"],"theme":"keep","private":"FAKE-PRIVATE"}`)
	put(t, omp, `{"name":"omp-plugins","private":true,"dependencies":{"existing-plugin":"1.2.3"}}`)
	piDoc := f.document("native:pi-packages")
	ompDoc := f.document("native:omp-plugins")
	same(t, parse(t, piDoc.Content), parse(t, "["+existing+"]"))
	same(t, parse(t, ompDoc.Content), parse(t, `{"existing-plugin":"1.2.3"}`))

	put(t, piDoc.Path, packages)
	put(t, ompDoc.Path, dependencies)
	ok(t, f.ConfigureGlobals())
	same(t, object(t, pi), parse(t, `{"packages":`+packages+`,"extensions":["shared.ts"],"skills":["shared-skills"],"theme":"keep","private":"FAKE-PRIVATE"}`))
	same(t, object(t, omp), parse(t, `{"name":"omp-plugins","private":true,"dependencies":`+dependencies+`}`))
	put(t, pi, `{"packages":[`+existing+`]}`)
	ok(t, f.ConfigureGlobals())
	same(t, object(t, pi).Get("packages"), parse(t, packages))

	for _, invalid := range []struct{ id, content, reason string }{
		{piDoc.ID, "{}", "Each package"},
		{piDoc.ID, "[null]", "Each package"},
		{ompDoc.ID, `{"plugin":true}`, "version strings"},
	} {
		_, err := f.SaveDocument(invalid.id, invalid.content, f.document(invalid.id).Revision)
		rejects(t, err, invalid.reason)
	}
}

func TestMissingPiPackagesProjectAsAnEmptyArray(t *testing.T) {
	f := newFixture(t)
	same(t, parse(t, f.document("native:pi-packages").Content), []any{})
	ok(t, f.captureSource("native:pi-packages"))
	same(t, parse(t, f.document("native:pi-packages").Content), []any{})
}

func TestGlobalConfigurationLivesInTheRepository(t *testing.T) {
	f := newFixture(t)
	settings := f.home(".claude/settings.json")
	put(t, settings, "{ // retain comment\n\"private\":\"FAKE-PRIVATE\", \"hooks\":{\"Stop\":[]}}")
	ok(t, os.RemoveAll(f.ai("hooks/claude.json")))
	put(t, f.ai("AGENTS.md"), "Shared instructions.")
	ok(t, f.ConfigureGlobals())
	for _, doc := range f.state().Documents {
		check(t, inside(f.ai(""), doc.Path), "%s is outside ai: %s", doc.ID, doc.Path)
	}
	for _, file := range []string{".codex/AGENTS.md", ".claude/CLAUDE.md", ".config/opencode/AGENTS.md"} {
		same(t, must[string](t)(os.Readlink(f.home(file))), f.ai("AGENTS.md"))
	}
	hook := f.document("hooks:claude")
	same(t, hook.Path, f.ai("hooks/claude.json"))
	check(t, !strings.Contains(hook.Content, "FAKE-PRIVATE"), "content leaks a private field")
	must[Content](t)(f.SaveDocument(hook.ID, `{"SessionStart":[]}`, hook.Revision))
	same(t, object(t, hook.Path), parse(t, `{"SessionStart":[]}`))
	check(t, strings.Contains(text(t, settings), "// retain comment"), "comment lost")
	same(t, object(t, settings).Get("private"), "FAKE-PRIVATE")
	same(t, object(t, settings).Get("hooks"), parse(t, `{"SessionStart":[]}`))

	put(t, hook.Path, `{"Stop":[]}`)
	ok(t, f.ConfigureGlobals())
	same(t, object(t, settings).Get("hooks"), parse(t, `{"Stop":[]}`))
	put(t, f.home("private.json"), "PRIVATE")
	ok(t, os.Remove(hook.Path))
	link(t, f.home("private.json"), hook.Path)
	_, err := f.ReadDocument(hook.ID)
	rejects(t, err, "real files inside")
}

func TestDisplacedGlobalFileIsKept(t *testing.T) {
	f := newFixture(t)
	put(t, f.ai("AGENTS.md"), "Shared instructions.")
	put(t, f.home(".claude/CLAUDE.md"), "My own notes")
	ok(t, f.ConfigureGlobals())
	folder := filepath.Join(f.Data, "original-global-files")
	names := fileNames(folder)
	check(t, len(names) == 1 && text(t, filepath.Join(folder, names[0])) == "My own notes", "kept files: %v", names)
}
