package agenthub

import (
	"os"
	"testing"
)

func symlink(target, path string) error { return os.Symlink(target, path) }

func TestProjectionEditsPreserveUnrelatedSettings(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		w.put(".claude/settings.json", "{ // preserve\n\"secret\":\"do-not-return\", \"hooks\": {}}")
		w.state()
		stale := w.document("hooks:claude").text("revision")
		w.save("hooks:claude", `{"Stop":[]}`)
		w.tree("after the save")
		w.post("/api/document/save", object{"id": "hooks:claude", "content": "{}", "revision": stale})
		backup := w.state().text("backups", 0, "id")
		w.post("/api/document/restore", object{"backupId": backup, "revision": stale})
		w.post("/api/document/restore", object{"backupId": backup, "revision": w.document("hooks:claude").text("revision")})
		for _, id := range []string{"", "nope", "../../state", "00000000-0000-4000-8000-000000000000"} {
			w.post("/api/document/restore", object{"backupId": id, "revision": stale})
		}
	})
}

func TestEditsKeepTheLayoutOfSettings(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		w.state()
		for _, original := range []string{
			`{"a":1,"hooks":{"Stop":[]},"b":2}`,
			`{"a":1}`,
			"{\n\t\"a\": 1,\n\t\"hooks\": {\n\t\t\"Stop\": [] // why\n\t}\n}\n",
			"{\n    \"a\": [1, 2,\n      3],\n    /* block */ \"b\": null, // tail\n}\n",
			"{\r\n  \"a\": 1,\r\n  \"hooks\": null\r\n}\r\n",
			"\ufeff{\"a\": 1.50, \"e\": 1e3, \"big\": 12345678901234567890}",
			"",
			"  ",
			"{\"a\":\"\\u00e9 \\/ \\ud83d\\ude00\",\"hooks\":[]}",
			"// only\n{}",
			"{\"hooks\":{},\"hooks\":{\"Twice\":[]}}",
			"[]",
			"{\"a\":}",
		} {
			w.record("settings %q", original)
			w.put(".claude/settings.json", original)
			w.remove(w.ai("hooks/claude.json"))
			w.save("hooks:claude", `{"Stop":[{"hooks":[{"type":"command","command":"echo \"é\" && true","timeout":5}]}],"Empty":{},"n":-0.5}`)
			w.record("became %q", w.text(".claude/settings.json"))
			w.save("hooks:claude", "{}")
			w.record("became %q", w.text(".claude/settings.json"))
		}
	})
}

func TestDocumentsRejectInvalidContent(t *testing.T) {
	compare(t, func(w *world) {
		w.put(".pi/agent/settings.json", `{"skills":[],"private":"FAKE-PRIVATE"}`)
		w.put(".omp/plugins/package.json", `{"name":"omp-plugins","dependencies":{}}`)
		w.serve()
		w.state()
		for _, invalid := range [][2]string{
			{"hooks:claude", "broken"}, {"hooks:claude", "[]"}, {"hooks:claude", ""}, {"hooks:codex", "null"}, {"hooks:codex", `{"hooks":{"Stop":[]}}`},
			{"native:claude", `[]`}, {"native:claude", `{"a@b":true}`}, {"native:codex", "{}"}, {"native:pi", "{}"}, {"native:pi", `["x"]`},
			{"plugins:opencode", "{}"}, {"plugins:opencode", `["one"]`}, {"native:pi-packages", "{}"}, {"native:pi-packages", "[null]"}, {"native:pi-packages", `[{"source":""}]`}, {"native:pi-packages", `["npm:x"]`},
			{"native:omp-plugins", `{"plugin":true}`}, {"native:omp-plugins", `{"plugin":"1"}`}, {"native:pi-extensions", `["a.ts"]`},
			{"instructions:claude", "Text\n"}, {"instructions:claude", ""}, {"unknown:id", "x"}, {"library:manifest", "{}"}, {"library:manifest", "{"},
		} {
			w.save(invalid[0], invalid[1])
		}
		skill := w.state().text("skills", 0, "documentId")
		for _, content := range []string{"no frontmatter", skillText("example", "Changed"), skillText("renamed", "x"), "---\nname: [\n---\n", "---\nname: example\n---\n", "---\nname: example\ndescription: 3\n---\n"} {
			w.save(skill, content)
		}
		w.save("hooks:claude", `{"pad":"`+string(make2MB())+`"}`)
	})
}

func make2MB() []byte {
	pad := make([]byte, 2<<20)
	for i := range pad {
		pad[i] = 'x'
	}
	return pad
}

func TestSymlinksCannotEscapeAProject(t *testing.T) {
	compare(t, func(w *world) {
		w.mkdir("project")
		w.mkdir("outside")
		w.put("project/AGENTS.md", "Project rules")
		w.link("outside", "project/.github")
		w.serve()
		w.post("/api/project/select", object{"path": w.path("project")})
		w.post("/api/project/select", object{"path": w.path("project") + "/"})
		state := w.state()
		for _, tool := range []string{"copilot", "shared", "claude"} {
			for _, item := range state.at("documents").([]any) {
				document := item.(object)
				id := document["id"].(string)
				if document["tool"] == tool && len(id) > 8 && id[:8] == "project:" {
					w.document(id)
					w.save(id, "Edited")
				}
			}
		}
		w.mkdir(".ssh/keys")
		w.mkdir("Library/thing")
		w.put("file", "x")
		w.link("/tmp", "elsewhere")
		for _, path := range []string{"relative", "", w.home, w.path("missing"), w.path("file"), w.path(".ssh/keys"), w.path("Library/thing"), w.path(".claude"), w.path("elsewhere"), "/tmp", w.path("project/..")} {
			w.post("/api/project/select", object{"path": path})
		}
	})
}

func TestPluginTogglesKeepSymlinksAndConcealSources(t *testing.T) {
	compare(t, func(w *world) {
		w.put(".dotfiles/claude.json", `{"enabledPlugins":{},"private":"secret"}`)
		w.link(".dotfiles/claude.json", ".claude/settings.json")
		w.put(".claude/plugins/installed_plugins.json", ` {"plugins":{"test@market":[{"scope":"user","version":"1.2"}],"project@market":[{"scope":"project"}],"old@market":{"version":"3"},"odd":[]}}`)
		w.serve()
		w.post("/api/plugins/toggle", object{"tool": "claude", "id": "test@market", "enabled": false})
		w.tree("after the toggle")
		w.post("/api/plugins/toggle", object{"tool": "claude", "id": "test@market", "enabled": true})
		w.post("/api/plugins/toggle", object{"tool": "claude", "id": "project@market", "enabled": false})
		w.post("/api/plugins/toggle", object{"tool": "claude", "id": "test@market", "enabled": "yes"})
		w.post("/api/plugins/toggle", object{"tool": "claude", "id": "missing", "enabled": true})
		w.put(".codex/config.toml", "token = \"FAKE-PRIVATE-TOKEN\"\n[plugins\n")
		w.document("native:codex")
		w.state()
	})
}

func TestOpenCodePluginsCanBeDisabledAndRestored(t *testing.T) {
	compare(t, func(w *world) {
		w.put(w.ai("opencode/plugins/local/index.ts"), "export {}")
		w.put(w.ai("plugins/other/src/index.ts"), "export {}")
		w.put(".config/opencode/opencode.jsonc", `{"plugins":["first",{"package":"second","options":{"a":1}},"`+w.ai("opencode/plugins/local")+`","`+w.ai("plugins/other/")+`","`+w.ai("plugins/../secret")+`"]}`)
		w.serve()
		for _, item := range w.state().at("documents").([]any) {
			document := item.(object)
			if document["kind"] == "hook-source" {
				w.document(document["id"].(string))
				w.save(document["id"].(string), "export const x = 1\n")
			}
		}
		for _, enabled := range []bool{false, false, true, true} {
			w.post("/api/plugins/toggle", object{"tool": "opencode", "id": "second", "enabled": enabled})
			w.state()
		}
	})
}

func TestPiProjectionConcealsFields(t *testing.T) {
	compare(t, func(w *world) {
		w.put(".pi/agent/settings.json", ` {"skills":[],"private":"FAKE-PRIVATE","packages":["npm:a",{"source":"npm:b","skills":["x"]}]}`)
		w.serve()
		w.state()
		w.document("native:pi")
		w.sync()
		w.state()
		w.save("native:opencode-skills", `["additional-root"]`)
		w.state()
		w.sync()
		w.state()
	})
}

func TestPackageProjectionsReconcile(t *testing.T) {
	const existing = `{"source":"npm:existing-extension","extensions":["./index.ts"],"skills":[]}`
	compare(t, func(w *world) {
		w.put(".pi/agent/settings.json", `{"packages":[`+existing+`],"extensions":["shared.ts"],"skills":["shared-skills"],"theme":"keep","private":"FAKE-PRIVATE"}`)
		w.put(".omp/plugins/package.json", `{"name":"omp-plugins","private":true,"dependencies":{"existing-plugin":"1.2.3"}}`)
		w.serve()
		w.document("native:pi-packages")
		w.document("native:omp-plugins")
		w.put(w.ai("config/native-pi-packages.json"), `[`+existing+`,{"source":"npm:@plannotator/pi-extension@0.28.23","skills":[]}]`)
		w.put(w.ai("config/native-omp-plugins.json"), `{"existing-plugin":"1.2.3","@plannotator/pi-extension":"0.28.23"}`)
		w.stop()
		w.serve()
		w.tree("after a restart")
		w.stop()
		w.put(".pi/agent/settings.json", `{"packages":[`+existing+`]}`)
		w.serve()
	})
}

func TestGlobalConfigurationLivesInTheRepository(t *testing.T) {
	compare(t, func(w *world) {
		w.put(".claude/settings.json", "{ // retain comment\n\"private\":\"FAKE-PRIVATE\", \"hooks\":{\"Stop\":[]}}")
		w.put(w.ai("AGENTS.md"), "Shared instructions.")
		w.put(".claude/CLAUDE.md", "My own notes")
		w.serve()
		w.state()
		w.document("hooks:claude")
		w.save("hooks:claude", `{"SessionStart":[]}`)
		w.save("instructions:codex", "Shared instructions, edited.")
		w.put(w.ai("hooks/claude.json"), `{"Stop":[]}`)
		w.stop()
		w.serve()
		w.tree("after an edit of the source")
		w.put("private.json", "PRIVATE")
		w.remove(w.ai("hooks/claude.json"))
		w.link("private.json", w.ai("hooks/claude.json"))
		w.document("hooks:claude")
		w.save("hooks:claude", "{}")
		w.stop()
		w.serve()
		w.state()
	})
}

func TestEveryOptionalAgentIsListed(t *testing.T) {
	compare(t, func(w *world) {
		for _, folder := range []string{".gemini", ".cursor", ".copilot", ".pi/agent", ".factory", ".grok", ".omp/agent", ".config/goose"} {
			w.mkdir(folder)
		}
		w.fakes("amp", "claude", "cn")
		w.put(".cursor/hooks.json", `{"version":1,"hooks":{"stop":[{"command":"true"}]}}`)
		w.put(".codex/hooks.json", `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"a"},{"type":"command","command":"b"}]}],"Odd":3}}`)
		w.put(".gemini/settings.json", `{"hooks":{"AfterTool":[]},"secret":"FAKE"}`)
		w.serve()
		w.state()
		for _, id := range []string{"hooks:cursor", "hooks:codex", "hooks:gemini", "hooks:grok-build", "instructions:droid"} {
			w.document(id)
		}
		w.sync()
		w.state()
	})
}
