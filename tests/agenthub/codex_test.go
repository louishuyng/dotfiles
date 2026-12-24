package agenthub

import (
	"encoding/json"
	"testing"
)

const remotePlugins = `{"marketplaces":[{"name":"remote","path":null,"plugins":[
	{"id":"one@remote","name":"one","installed":true,"enabled":true,"version":"1","source":{"type":"remote"}},
	{"id":"two@remote","name":"two","installed":true,"source":{"type":"remote"},"localVersion":"2","path":"/two"},
	{"name":"four","installed":true,"enabled":false,"source":{"type":"local"}},
	{"id":"three@remote","name":"three","installed":false,"enabled":true,"source":{"type":"remote"}}]}]}`

func remoteScript() codexScript {
	return codexScript{
		Replies: map[string]json.RawMessage{"plugin/installed": json.RawMessage(remotePlugins)},
		Remote: []codexSkill{
			{Name: "one", Path: "/one/SKILL.md", Enabled: true, PluginID: "one@remote"},
			{Name: "two", Path: "/two/SKILL.md", Enabled: true, PluginID: "two@remote"},
		},
	}
}

func TestCodexCatalogueLoadsRemoteSkills(t *testing.T) {
	compare(t, func(w *world) {
		w.codex(remoteScript())
		w.serve()
		w.state()
		w.sync()
		w.state()
	})
}

func TestACodexOverrideDisablesItsSkills(t *testing.T) {
	compare(t, func(w *world) {
		w.put(".codex/config.toml", "[plugins.\"one@remote\"]\nenabled = false\n")
		w.codex(remoteScript())
		w.serve()
		w.state()
		w.sync()
		w.state()
	})
}

func TestCodexPreferencesKeepUnrelatedOnes(t *testing.T) {
	compare(t, func(w *world) {
		w.differs("members keep the order of the file", `{"enabled":false,"name":"unrelated",`, `{"name":"unrelated","enabled":false,`)
		w.put(".codex/config.toml", `
[plugins."one@remote"]
enabled = true
[hooks]
token = "private-fixture"
[[skills.config]]
path = "/remote/SKILL.md"
enabled = false
[[skills.config]]
name = "unrelated"
enabled = false
extra = 2026-01-02T03:04:05Z
[[skills.config]]
path = "`+w.ai("skills/example/SKILL.md")+`"
enabled = false
`)
		w.serve()
		w.sync()
		w.state()
	})
}

func TestCodexRejectsBrokenSettings(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		for _, config := range []string{"secret = \"private-fixture\"\nbroken = ??", "[skills]\nconfig = \"invalid\"\n", "[skills]\nconfig = [1]\n", "a = 1\na = 2\n"} {
			w.put(".codex/config.toml", config)
			w.sync()
			w.state()
		}
		w.tree("after the refusals")
	})
}

func TestCodexPluginWritesReportErrors(t *testing.T) {
	compare(t, func(w *world) {
		w.codex(remoteScript())
		w.serve()
		w.post("/api/plugins/toggle", object{"tool": "codex", "id": "one@remote", "enabled": false})
		w.post("/api/plugins/toggle", object{"tool": "codex", "id": "invalid", "enabled": true})
		w.sync()
		w.post("/api/plugins/toggle", object{"tool": "codex", "id": "two@remote", "enabled": false})
		script := remoteScript()
		script.Errors = map[string]string{"config/value/write": "unsupported method", "plugin/read": "cannot read"}
		w.codex(script)
		w.post("/api/plugins/toggle", object{"tool": "codex", "id": "one@remote", "enabled": true})
		w.sync()
	})
}

func TestCodexFailuresAreReported(t *testing.T) {
	compare(t, func(w *world) {
		for _, script := range []codexScript{
			{Exit: true}, {Raw: "not json"}, {Raw: "[]"}, {Errors: map[string]string{"initialize": "too old"}}, {Errors: map[string]string{"skills/list": "no skills"}},
			{Replies: map[string]json.RawMessage{"plugin/installed": json.RawMessage(`{"marketplaceLoadErrors":[{"message":"offline"},{}]}`), "skills/list": json.RawMessage(`{"data":[{"errors":[{"message":"bad skill"},{}],"skills":[]}]}`)}},
		} {
			w.record("script %s", encode(script))
			w.codex(script)
			w.serve()
			w.state()
			w.post("/api/sync/preview", object{})
			w.stop()
		}
		w.remove(w.base + "/bin/codex")
		w.serve()
		w.state()
		w.post("/api/sync/preview", object{})
	})
}
