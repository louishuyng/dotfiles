package hub

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dotfiles/agent-hub/internal/jsondoc"
)

func TestSyncPreservesExistingFolderAndRejectsStalePreviews(t *testing.T) {
	f := newFixture(t)
	live := f.home(".claude/skills")
	put(t, filepath.Join(live, "keep.txt"), "keep")
	must[SyncPlan](t)(f.SyncPreview())
	_, err := f.SyncApply("invalid")
	rejects(t, err, "Preview")
	f.sync()
	same(t, must[string](t)(os.Readlink(live)), filepath.Join(f.Data, "skills/claude"))

	sync := f.saved().Object("sync")
	same(t, sync.Get("count"), int64(1))
	for _, item := range sync.Array("rollback") {
		if entry := item.(*jsondoc.Object); entry.String("path") == live {
			same(t, text(t, filepath.Join(entry.String("previous"), "keep.txt")), "keep")
		}
	}
	for _, target := range []string{"codex", "claude", "opencode"} {
		result := f.check(target)
		check(t, result.Matched == 1 && result.Status == "synced", "%+v", result)
	}
	put(t, filepath.Join(f.Data, "skills/claude/extra.txt"), "unexpected")
	same(t, f.check("claude").Status, "drift")
}

func TestSyncValidatesFirstAndReversesSwapsAfterFailure(t *testing.T) {
	f := newFixture(t)
	live := f.home(".claude/skills")
	put(t, filepath.Join(live, "keep.txt"), "keep")
	bad := filepath.Join(f.Data, "skills/opencode")
	link(t, live, bad)
	plan := must[SyncPlan](t)(f.SyncPreview())
	_, err := f.SyncApply(plan.Revision)
	rejects(t, err, "Managed export must be a directory")
	same(t, text(t, filepath.Join(live, "keep.txt")), "keep")
	check(t, !f.saved().Has("sync"), "a refused sync was recorded")

	ok(t, os.Remove(bad))
	put(t, filepath.Join(bad, "unexpected"), "keep")
	settings := f.home(".claude/settings.json")
	const original = ` {"hooks":{},"private":"keep-private"}`
	put(t, settings, original)
	plan = must[SyncPlan](t)(f.SyncPreview())
	f.write = func(path, content string) error {
		if path == f.stateFile() && strings.Contains(content, `"sync":`) && !strings.Contains(content, `"syncPending":`) {
			return errors.New("fixture commit failure")
		}
		return writeAtomic(path, content)
	}
	_, err = f.SyncApply(plan.Revision)
	rejects(t, err, "fixture commit failure")
	same(t, text(t, filepath.Join(live, "keep.txt")), "keep")
	same(t, text(t, filepath.Join(bad, "unexpected")), "keep")
	same(t, text(t, settings), original)
	check(t, !hasAny(f.saved(), "syncPending", "nativePending"), "journal left behind")
}

func TestSyncPreservesRealFilesAddedToAnExport(t *testing.T) {
	f := newFixture(t)
	f.sync()
	source := filepath.Join(f.Data, "skills/claude")
	put(t, filepath.Join(source, "notes.txt"), "keep notes")
	put(t, filepath.Join(source, "herdr-projects/SKILL.md"), "keep skill")
	f.sync()
	check(t, slices.Equal(fileNames(source), []string{"example"}), "export: %v", fileNames(source))
	same(t, must[string](t)(os.Readlink(filepath.Join(source, "example"))), f.ai("skills/example"))
	backups := must[[]string](t)(filepath.Glob(source + ".before-*"))
	if len(backups) != 1 {
		t.Fatalf("backups: %v", backups)
	}
	same(t, text(t, filepath.Join(backups[0], "notes.txt")), "keep notes")
	same(t, text(t, filepath.Join(backups[0], "herdr-projects/SKILL.md")), "keep skill")
	f.sync()
	check(t, slices.Equal(must[[]string](t)(filepath.Glob(source+".before-*")), backups), "backups changed")
}

func TestManifestOwnsTheSetAndCodexExtrasAreDisabled(t *testing.T) {
	f := newFixture(t)
	extra := f.home(".codex/plugin-extra/SKILL.md")
	put(t, extra, "extra")
	f.codex.skills = append(f.codex.skills, NativeSkill{Name: "vendor:extra", Path: extra, Enabled: true})
	ok(t, f.CreateSkill("second", "Second skill", "Useful."))
	second := f.ai("skills/second/SKILL.md")
	f.codex.skills = append(f.codex.skills, NativeSkill{Name: "second", Path: second, Enabled: true})
	state := f.state()
	check(t, len(state.Skills) == 2 && state.Skills[0].Name == "example" && state.Skills[1].Name == "second", "%+v", state.Skills)
	same(t, state.Library.Name, "LX14-AI-Skills")

	ok(t, f.ToggleSkill(f.skillID("second"), false))
	f.sync()
	for _, path := range []string{extra, second} {
		enabled, found := f.codex.preference(path)
		check(t, found && !enabled, "%s was not disabled", path)
	}
	same(t, f.check("codex").Status, "synced")
	for _, target := range f.syncTargets() {
		check(t, slices.Equal(fileNames(target.Path), []string{"example"}), "%s: %v", target.Target, fileNames(target.Path))
	}
	f.codex.skills = append(f.codex.skills, NativeSkill{Name: "updated-plugin:extra", Path: extra, Enabled: true})
	f.forgetNative()
	codex := f.check("codex")
	same(t, codex.Status, "synced")
	check(t, contains(codex.Notes, "extra native skill"), "notes: %v", codex.Notes)
}

func TestSetupMovesDisabledFoldersToARecoveryCopy(t *testing.T) {
	f := newFixture(t)
	ok(t, f.CreateSkill("disabled", "Unused", "Preserve this."))
	ok(t, f.ToggleSkill(f.skillID("disabled"), false))
	result := must[SetupResult](t)(Setup(f.Config, false))
	check(t, result.Count == 1 && inside(f.Data, result.Recovery), "%+v", result)
	check(t, strings.Contains(text(t, filepath.Join(result.Recovery, "disabled/SKILL.md")), "Preserve this."), "content lost")
	check(t, len(f.state().Skills) == 1, "skill still in the library")
	rerun := must[SetupResult](t)(Setup(f.Config, false))
	check(t, rerun.Count == 1 && rerun.Recovery == "", "%+v", rerun)
}

func TestFailedPreviewPreservesDisabledFolders(t *testing.T) {
	f := newFixture(t)
	ok(t, f.CreateSkill("disabled", "Unused", "Keep it."))
	ok(t, f.ToggleSkill(f.skillID("disabled"), false))
	f.codex.failure = errors.New("Codex unavailable")
	_, err := Setup(f.Config, false)
	rejects(t, err, "Cannot safely reconcile Codex")
	check(t, strings.Contains(text(t, f.ai("skills/disabled/SKILL.md")), "Keep it."), "content lost")
	check(t, !f.saved().Has("prunePending"), "journal left behind")
}

func TestElevenSkillsProduceElevenLinks(t *testing.T) {
	f := newFixture(t)
	for i := range 10 {
		name := fmt.Sprintf("skill-%d", i+1)
		ok(t, f.CreateSkill(name, "Required skill", "Use this."))
		f.codex.skills = append(f.codex.skills, NativeSkill{Name: name, Path: f.ai("skills/" + name + "/SKILL.md"), Enabled: true})
	}
	f.sync()
	for _, target := range f.syncTargets() {
		check(t, len(fileNames(target.Path)) == 11, "%s: %v", target.Target, fileNames(target.Path))
	}
	codex := f.check("codex")
	check(t, codex.Matched == 11 && codex.Expected == 11 && codex.Status == "synced", "%+v", codex)
}

func TestClaudePluginSuppressionNeedsConsent(t *testing.T) {
	f := newFixture(t)
	settings := f.home(".claude/settings.json")
	plugin := f.home(".claude/plugins/vendor")
	put(t, filepath.Join(plugin, "skills/extra/SKILL.md"), "extra")
	put(t, f.home(".claude/plugins/installed_plugins.json"), `{"plugins":{"vendor@market":[{"scope":"user","installPath":"`+plugin+`"}]}}`)
	put(t, settings, `{"enabledPlugins":{"vendor@market":true},"hooks":{"Stop":[]},"skillOverrides":{"example":"off"}}`)
	put(t, f.home(".claude/commands/implement.md"), "Implement this.")
	audit := must[*skillAudit](t)(f.auditSkills(must[Library](t)(f.library()), true))
	check(t, contains(audit.issues["claude"], "example: disabled"), "issues: %v", audit.issues["claude"])

	f.sync()
	value := object(t, settings)
	same(t, value.Object("enabledPlugins").Get("vendor@market"), true)
	same(t, value.Object("skillOverrides").Get("implement"), "off")
	same(t, value.Object("skillOverrides").Get("example"), "on")
	same(t, value.Get("hooks"), parse(t, `{"Stop":[]}`))
	claude := f.check("claude")
	check(t, claude.Status == "synced" && contains(claude.Notes, "vendor@market"), "%+v", claude)

	ok(t, f.updateState(func(state *jsondoc.Object) { state.Set("strictPluginConsent", true) }))
	f.sync()
	value = object(t, settings)
	same(t, value.Object("enabledPlugins").Get("vendor@market"), false)
	same(t, value.Get("hooks"), parse(t, `{"Stop":[]}`))
	same(t, f.check("claude").Status, "synced")
}

func TestRecoveryChecksRootsAndResumesACrash(t *testing.T) {
	f := newFixture(t)
	var roots []any
	var paths []string
	for _, name := range []string{"first", "second"} {
		live := f.home(name)
		source := filepath.Join(f.Data, "skills", name)
		ok(t, os.MkdirAll(source, 0o755))
		put(t, filepath.Join(live+".original", "original"), "keep")
		link(t, source, live)
		roots = append(roots, jsondoc.NewObject("path", live, "previous", live+".original"))
		paths = append(paths, live)
	}
	restore := func() error { return RestoreSkills(f.Home, f.Root, f.Data) }
	rollback := jsondoc.NewObject("rollback", roots)
	ok(t, f.saveState(jsondoc.NewObject("sync", rollback)))
	ok(t, os.Remove(paths[0]))
	ok(t, os.Mkdir(paths[0], 0o755))
	rejects(t, restore(), "changed skill root")
	must[string](t)(os.Readlink(paths[1]))

	ok(t, os.Remove(paths[0]))
	link(t, filepath.Join(f.Data, "skills/first"), paths[0])
	ok(t, os.Remove(paths[1]))
	ok(t, os.Rename(paths[1]+".original", paths[1]))
	ok(t, f.saveState(jsondoc.NewObject("sync", rollback, "restorePending", roots[1])))
	ok(t, restore())
	for _, path := range paths {
		same(t, text(t, filepath.Join(path, "original")), "keep")
	}
	check(t, !hasAny(f.saved(), "sync", "restorePending"), "state: %s", jsondoc.Stringify(f.saved()))
	ok(t, restore())
}

func TestRecoveryUndoesASyncThatStoppedHalfway(t *testing.T) {
	f := newFixture(t)
	settings := f.home(".claude/settings.json")
	put(t, settings, `{"private":"original"}`)
	put(t, f.home(".claude/skills/keep.txt"), "keep")
	before := f.saved()
	plan := must[SyncPlan](t)(f.SyncPreview())
	// Failing the commit and the rollback leaves what a power cut would leave.
	f.write = func(path, content string) error {
		if path == f.stateFile() && !strings.Contains(content, `"syncPending":`) && strings.Contains(content, `"sync":`) {
			f.write = func(string, string) error { return errors.New("power cut") }
			return errors.New("power cut")
		}
		return writeAtomic(path, content)
	}
	_, err := f.SyncApply(plan.Revision)
	rejects(t, err, "Sync recovery could not finish")
	check(t, f.saved().Has("syncPending"), "no journal to recover from")
	ok(t, RestoreSkills(f.Home, f.Root, f.Data))
	same(t, text(t, settings), `{"private":"original"}`)
	same(t, text(t, f.home(".claude/skills/keep.txt")), "keep")
	check(t, !hasAny(f.saved(), "syncPending", "nativePending", "sync"), "journal left behind")
	check(t, len(f.saved().Array("backups")) > len(before.Array("backups")), "backups lost")
}

func TestOmpJoinsOnlyWhenItsFolderExists(t *testing.T) {
	f := newFixture(t)
	isOmp := func(target syncTarget) bool { return target.Target == "omp" }
	check(t, !slices.ContainsFunc(f.syncTargets(), isOmp), "omp without a config folder")
	ok(t, os.MkdirAll(f.home(".omp/agent"), 0o755))
	targets := f.syncTargets()
	same(t, targets[slices.IndexFunc(targets, isOmp)].Path, f.home(".omp/agent/skills"))
}

func TestSharingActivatesOnCreationAndIncludesNewAgents(t *testing.T) {
	f := newFixture(t)
	agents := func(names ...string) func() []syncTarget {
		return func() []syncTarget {
			var targets []syncTarget
			for _, name := range names {
				targets = append(targets, syncTarget{name, f.home("." + name + "/skills"), filepath.Join(f.Data, "skills", name)})
			}
			return targets
		}
	}
	f.targets = agents("codex", "claude", "opencode")
	ok(t, f.MaintainSync(true))
	before := f.saved().Object("sync").String("fingerprint")
	f.targets = agents("codex", "claude", "opencode", "cursor")
	ok(t, f.MaintainSync(false))
	same(t, f.saved().Object("sync").String("fingerprint"), before)
	same(t, realOr(f.home(".cursor/skills/example"), ""), f.ai("skills/example"))
	ok(t, f.CreateSkill("added", "New shared skill", "Instructions"))
	ok(t, f.MaintainSync(true))
	same(t, realOr(f.home(".cursor/skills/added"), ""), f.ai("skills/added"))
}
