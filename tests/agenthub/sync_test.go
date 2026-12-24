package agenthub

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func (w *world) export(name string) string { return filepath.Join(w.data, "skills", name) }

func (w *world) skillID(name string) string {
	return w.state().find("skills", "name", name).text("id")
}

func TestSyncPreservesFoldersAndRejectsStalePreviews(t *testing.T) {
	compare(t, func(w *world) {
		w.put(".claude/skills/keep.txt", "keep")
		w.serve()
		w.post("/api/sync/apply", object{"revision": "invalid"})
		old := w.post("/api/sync/preview", object{}).text("revision")
		w.put(".claude/settings.json", `{"changed":true}`)
		w.post("/api/sync/apply", object{"revision": old})
		w.sync()
		w.tree("after the sync")
		w.state()
		w.put(filepath.Join(w.export("claude"), "extra.txt"), "unexpected")
		w.state()
		w.sync()
		w.state()
	})
}

func TestSyncChecksEveryFolderBeforeMovingOne(t *testing.T) {
	compare(t, func(w *world) {
		w.put(".claude/skills/keep.txt", "keep")
		w.link(".claude/skills", w.export("opencode"))
		w.serve()
		w.sync()
		w.tree("after the refusal")
	})
}

func TestAFailedSyncIsReversed(t *testing.T) {
	compare(t, func(w *world) {
		w.put(".claude/skills/keep.txt", "keep")
		w.put(filepath.Join(w.export("opencode"), "unexpected"), "keep")
		w.put(".claude/settings.json", ` {"hooks":{},"private":"keep-private"}`)
		w.serve()
		w.codex(codexScript{Errors: map[string]string{"config/batchWrite": "refused by the test"}})
		w.sync()
		w.tree("after Codex refused")
		w.codex(codexScript{})
		w.mkdir(".agents")
		w.chmod(".agents", 0o555)
		w.sync()
		w.chmod(".agents", 0o755)
		w.tree("after a folder refused")
		w.sync()
	})
}

func TestSyncPreservesRealFilesAddedToAnExport(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		w.sync()
		w.put(filepath.Join(w.export("claude"), "notes.txt"), "keep notes")
		w.put(filepath.Join(w.export("claude"), "herdr-projects/SKILL.md"), "keep skill")
		w.sync()
		w.state()
	})
}

func TestTheManifestOwnsTheSetAndCodexExtrasAreDisabled(t *testing.T) {
	compare(t, func(w *world) {
		w.put(".codex/plugin-extra/SKILL.md", "extra")
		w.codex(codexScript{Extra: []codexSkill{
			{Name: "vendor:extra", Path: w.path(".codex/plugin-extra/SKILL.md"), Enabled: true},
			{Name: "example-again", Path: w.ai("skills/example/SKILL.md"), Enabled: true},
		}})
		w.serve()
		w.post("/api/skills/create", object{"name": "second", "description": "Second skill", "content": "Useful."})
		w.post("/api/skills/toggle", object{"id": w.skillID("second"), "enabled": false})
		w.post("/api/skills/toggle", object{"id": w.skillID("second"), "enabled": 1})
		w.post("/api/skills/toggle", object{"id": "missing", "enabled": true})
		w.sync()
		w.state()
		w.post("/api/skills/toggle", object{"id": w.skillID("second"), "enabled": true})
		w.state()
	})
}

func TestSetupMovesDisabledFoldersToARecoveryCopy(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		w.post("/api/skills/create", object{"name": "disabled", "description": "Unused", "content": "Preserve this."})
		w.post("/api/skills/toggle", object{"id": w.skillID("disabled"), "enabled": false})
		w.stop()
		w.run("setup")
		w.tree("after the first setup")
		w.run("setup", "--strict-plugins")
		w.run("service", "restore-skills")
	})
}

func TestAFailedPreviewPreservesDisabledFolders(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		w.post("/api/skills/create", object{"name": "disabled", "description": "Unused", "content": "Keep it."})
		w.post("/api/skills/toggle", object{"id": w.skillID("disabled"), "enabled": false})
		w.stop()
		w.codex(codexScript{Exit: true})
		w.run("setup")
		w.tree("after the failure")
		w.codex(codexScript{Errors: map[string]string{"plugin/installed": "Codex unavailable"}})
		w.run("setup")
	})
}

func TestElevenSkillsProduceElevenLinks(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		for i := range 10 {
			w.post("/api/skills/create", object{"name": fmt.Sprintf("skill-%d", i+1), "description": "Required skill", "content": "Use this."})
		}
		w.sync()
		w.state()
	})
}

func TestClaudePluginSuppressionNeedsConsent(t *testing.T) {
	compare(t, func(w *world) {
		plugin := w.path(".claude/plugins/vendor")
		w.put(".claude/plugins/vendor/skills/extra/SKILL.md", "extra")
		w.put(".claude/plugins/commander/commands/deep/run.md", "run")
		w.put(".claude/plugins/quiet/README.md", "none")
		w.put(".claude/plugins/installed_plugins.json", `{"plugins":{"vendor@market":[{"scope":"user","installPath":"`+plugin+`"}],"commander@market":[{"scope":"user","installPath":"`+w.path(".claude/plugins/commander")+`"}],"quiet@market":[{"scope":"user","installPath":"`+w.path(".claude/plugins/quiet")+`"}]}}`)
		w.put(".claude/settings.json", `{"enabledPlugins":{"vendor@market":true},"hooks":{"Stop":[]},"skillOverrides":{"example":"off"}}`)
		w.put(".claude/commands/implement.md", "Implement this.")
		w.put(".claude/commands/group/inner.md", "Inner.")
		w.serve()
		w.sync()
		w.state()
		w.tree("without consent")
		w.stop()
		w.run("setup", "--strict-plugins")
		w.serve()
		w.state()
	})
}

func TestRecoveryChecksRootsAndResumesACrash(t *testing.T) {
	compare(t, func(w *world) {
		var roots [2]object
		for i, name := range []string{"first", "second"} {
			w.mkdir(w.export(name))
			w.put(name+".original/original", "keep")
			w.link(w.export(name), name)
			roots[i] = object{"path": w.path(name), "previous": w.path(name + ".original")}
		}
		w.put(".local/share/agent-hub/state.json", encode(object{"sync": object{"rollback": roots}}))
		w.remove("first")
		w.mkdir("first")
		w.run("service", "restore-skills")
		w.tree("after the refusal")
		w.remove("first")
		w.link(w.export("first"), "first")
		w.remove("second")
		w.must(os.Rename(w.path("second.original"), w.path("second")))
		w.put(".local/share/agent-hub/state.json", encode(object{"sync": object{"rollback": roots}, "restorePending": roots[1]}))
		w.run("service", "restore-skills")
		w.tree("after the recovery")
		w.run("service", "restore-skills")
		w.put(".local/share/agent-hub/state.json", encode(object{"sync": object{"rollback": []object{{"path": w.path("first"), "previous": nil}}}}))
		w.run("service", "restore-skills")
	})
}

const recoveryID = "00000000-0000-4000-8000-00000000000"

// interrupt leaves what a crash between two moves of a sync leaves.
func (w *world) interrupt() {
	backup := func(at int, path, content string, existed bool) string {
		id := fmt.Sprintf("%s%d", recoveryID, at)
		w.put(filepath.Join(w.data, "backups", id+".json"), encode(object{"path": path, "content": content, "existed": existed, "documentId": "native:claude"}))
		return id
	}
	w.put(".claude/skills.before/keep.txt", "keep")
	w.link(w.export("claude"), ".claude/skills")
	w.link(w.ai("skills/example"), filepath.Join(w.export("claude"), "example"))
	w.put(filepath.Join(w.export("claude")+".before", "old"), "old export")
	w.link(w.ai("skills/example"), filepath.Join(w.export("codex")+".stage", "example"))
	w.put(".claude/settings.json", `{"changed":"by the sync"}`)
	w.put(".codex/config.toml", "new = true\n")
	move := func(tool, path string, previous, displaced any) object {
		return object{"target": tool, "action": "Link shared catalogue", "path": w.path(path), "source": w.export(tool), "preserveExport": false, "stage": w.export(tool) + ".stage", "exportPrevious": displaced, "previous": previous, "replaceRoot": true}
	}
	w.put(".local/share/agent-hub/state.json", encode(object{
		"kept":          "value",
		"syncPending":   []object{move("codex", ".agents/skills", nil, nil), move("claude", ".claude/skills", w.path(".claude/skills.before"), w.export("claude")+".before")},
		"nativePending": []string{backup(1, w.path(".codex/config.toml"), "", false), backup(2, w.path(".claude/settings.json"), `{"private":"original"}`, true)},
	}))
}

func TestRecoveryUndoesASyncThatStoppedHalfway(t *testing.T) {
	compare(t, func(w *world) {
		w.interrupt()
		w.serve()
		w.state()
		w.sync()
		w.stop()
		w.run("setup")
		w.run("service", "restore-skills")
	})
}

func TestRecoveryRefusesUnsafeJournals(t *testing.T) {
	compare(t, func(w *world) {
		w.interrupt()
		w.put(filepath.Join(w.export("claude"), "added.txt"), "added")
		w.run("service", "restore-skills")
		w.tree("after a changed export")
		w.put("outside.txt", "outside")
		w.put(filepath.Join(w.data, "backups", recoveryID+"3.json"), encode(object{"path": w.path("outside.txt"), "content": "stolen", "existed": true}))
		w.put(filepath.Join(w.data, "backups", recoveryID+"4.json"), encode(object{"path": w.path(".claude") + "/../outside.txt", "content": "stolen", "existed": true}))
		for _, pending := range []object{
			{"nativePending": []any{recoveryID + "3"}},
			{"nativePending": []any{recoveryID + "4"}},
			{"nativePending": []any{recoveryID + "9"}},
			{"nativePending": []any{"../state"}},
			{"nativePending": []any{3}},
			{"prunePending": []object{{"source": w.path("outside.txt"), "backup": filepath.Join(w.data, "disabled-skills/x")}}},
			{"prunePending": []object{{"source": w.ai("skills/example"), "backup": w.path("outside.txt")}}},
			{"prunePending": []object{{"source": w.ai("skills/../../x"), "backup": filepath.Join(w.data, "disabled-skills/x")}}},
		} {
			w.put(".local/share/agent-hub/state.json", encode(pending))
			w.run("service", "restore-skills")
			w.run("setup")
		}
		w.put(filepath.Join(w.data, "disabled-skills/t/example/SKILL.md"), "moved")
		prune := object{"prunePending": []object{{"source": w.ai("skills/example"), "backup": filepath.Join(w.data, "disabled-skills/t/example")}}}
		w.put(".local/share/agent-hub/state.json", encode(prune))
		w.run("service", "restore-skills")
		w.remove(w.ai("skills/example"))
		w.run("service", "restore-skills")
		w.remove(".local/share/agent-hub/state.json")
		w.run("service", "restore-skills")
	})
}

func TestNewAgentsJoinAndReplacedRootsAreReported(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		w.post("/api/skills/create", object{"name": "added", "description": "New shared skill", "content": "Instructions"})
		w.stop()
		w.mkdir(".cursor")
		w.mkdir(".omp/agent")
		w.serve()
		w.state()
		w.stop()
		w.remove(".claude/skills")
		w.mkdir(".claude/skills")
		w.mkdir(".gemini")
		w.serve()
		w.state()
	})
}
