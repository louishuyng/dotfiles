package agenthub

import (
	"os/exec"
	"strings"
	"testing"
)

const policies = `{"servers":{},"hooks":[
	{"id":"adhd","context":"adhd","event":"sessionStart","enabled":true,"disabledAgents":[]},
	{"id":"ponytail","context":"ponytail","event":"sessionStart","enabled":true,"disabledAgents":[]},
	{"id":"review","skill":"review","event":"sessionStart","enabled":true,"disabledAgents":[]},
	{"id":"custom-text","text":"---\nKeep this exact text.\n${literal} <b>&amp; \u2028 é","event":"sessionStart","enabled":true,"disabledAgents":["cursor"]},
	{"id":"rules","context":"instructions","event":"sessionStart","enabled":true},
	{"id":"command","event":"stop","command":"true","enabled":true}]}`

func (w *world) policySkills() {
	w.put(w.ai("AGENTS.md"), "Rules\n")
	w.put(w.ai("skills/i-have-adhd/SKILL.md"), skillText("i-have-adhd", "ADHD instructions"))
	w.put(w.ai("skills/ponytail/SKILL.md"), skillText("ponytail", "\n\nPonytail instructions  \n\n"))
	w.put(w.ai("skills/review/SKILL.md"), "---\r\nname: review\r\ndescription: x\r\n---\r\nReview\ninstructions")
}

func (w *world) hookCommands() {
	for _, agent := range []string{"codex", "claude", "gemini", "cursor", "grok-build", "opencode", "pi", "droid"} {
		w.run("context", agent)
		for _, id := range []string{"adhd", "review", "custom-text", "command", "missing"} {
			w.run("hook", agent, id, "SessionStart")
		}
	}
}

func TestPolicyHooksKeepContentAndHonorOptOuts(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.policySkills()
		w.serve()
		w.share(policies)
		w.hookCommands()
		w.save("hook-context:review", skillText("review", "Updated Review instructions"))
		w.run("context", "claude")
		w.share(strings.Replace(policies, `"id":"ponytail","context":"ponytail","event":"sessionStart","enabled":true`, `"id":"ponytail","context":"ponytail","event":"sessionStart","enabled":false`, 1))
		w.hookCommands()
		w.stop()
		w.serve()
	})
}

func TestAgentsWithExtensionsReportThem(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.policySkills()
		w.put(".pi/agent/settings.json", `{"extensions":["`+w.ai("hooks/pi-extension.ts")+`"]}`)
		w.put(".config/opencode/opencode.jsonc", `{"plugins":["`+w.ai("plugins/opencode/shared-hooks")+`"]}`)
		w.serve()
		w.share(policies)
		w.put(".pi/agent/settings.json", `{broken`)
		w.put(".config/opencode/opencode.jsonc", `{"plugins":[]}`)
		w.get("/api/shared")
	})
}

func TestHookCommandsRejectUnknownArguments(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		for _, arguments := range [][]string{{"hook"}, {"hook", "claude"}, {"hook", "claude", "x"}, {"hook", "droid", "adhd", "SessionStart"}, {"hook", "claude", "adhd", "SessionStart"}, {"context"}, {"context", "claude"}, {"context", "unknown"}} {
			w.run(arguments...)
		}
		for _, setup := range []string{"broken SECRET", "", "[]", `{"hooks":3}`, `{"hooks":[1,{"id":"adhd","text":"t","enabled":true},{"id":"adhd","text":" ","enabled":true}]}`, `{"hooks":[{"id":"adhd","context":"adhd","enabled":true}]}`, `{"hooks":[{"id":"adhd","skill":"../x","enabled":true}]}`} {
			w.record("setup %q", setup)
			w.put(w.ai("config/shared-setup.json"), setup)
			w.run("hook", "claude", "adhd", "SessionStart")
			w.run("context", "claude")
		}
	})
}

func TestCommandLine(t *testing.T) {
	compare(t, func(w *world) {
		for _, arguments := range [][]string{
			{}, {"unknown"}, {"-h"}, {"--help"}, {"-bad"}, {"-root"}, {"service"}, {"service", "nothing"}, {"service", "status"}, {"service", "restore-skills"},
			{"vendor"}, {"vendor", "update"}, {"vendor", "check", "x"}, {"vendor", "update", "missing"}, {"vendor", "update", "../x"},
		} {
			w.run(arguments...)
		}
		w.policySkills()
		w.put(w.ai("config/shared-setup.json"), policies)
		w.run("-root", w.root, "context", "pi")
		w.run("--root="+w.root, "context", "pi")
		w.run("-root", "home/.dotfiles", "hook", "pi", "adhd", "x")
		w.run("-root", "home/.dotfiles", "context", "pi")
		w.run("-root", w.path("missing"), "context", "pi")
		w.run("-root", w.path("missing"), "setup")
		w.run("context", "pi", "-root", "x")
		w.run("--", "context", "pi")
		w.put(".local/share/agent-hub/state.json", `{"serviceUrl":"http://agent-hub.localhost"}`)
		w.run("service", "status")
	})
}

func TestShellQuotingSurvivesTheShell(t *testing.T) {
	compare(t, func(w *world) {
		w.agents()
		w.policySkills()
		w.serve()
		w.share(policies)
		command := w.text(".cursor/hooks.json")
		w.record("%s", command)
		output, err := exec.Command("/bin/sh", "-c", `printf '%s\n' 'it'\''s $HOME "quoted" ; true'`).Output()
		w.must(err)
		w.record("%s", output)
	})
}
