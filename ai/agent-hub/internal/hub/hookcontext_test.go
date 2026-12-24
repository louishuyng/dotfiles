package hub

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"dotfiles/agent-hub/internal/jsondoc"
)

func (f sharedFixture) contexts(tool string) []string {
	f.t.Helper()
	return must[[]string](f.t)(HookContexts(f.Root, tool, ""))
}

func (f sharedFixture) output(tool, id string) *jsondoc.Object {
	f.t.Helper()
	return must[*jsondoc.Object](f.t)(HookOutput(f.Root, tool, id, "SessionStart"))
}

func (f sharedFixture) cursorHooks() []any {
	f.t.Helper()
	return object(f.t, f.home(".cursor/hooks.json")).Object("hooks").Array("sessionStart")
}

func TestPolicyHooksKeepContentAndHonorOptOuts(t *testing.T) {
	f := newSharedFixture(t)
	put(t, f.ai("skills/i-have-adhd/SKILL.md"), skillText("i-have-adhd", "ADHD instructions"))
	put(t, f.ai("skills/ponytail/SKILL.md"), skillText("ponytail", "Ponytail instructions"))
	put(t, f.ai("skills/review/SKILL.md"), skillText("review", "Review instructions"))
	setup := parse(t, `{"servers":{},"hooks":[
		{"id":"adhd","context":"adhd","event":"sessionStart","enabled":true,"disabledAgents":[]},
		{"id":"ponytail","context":"ponytail","event":"sessionStart","enabled":true,"disabledAgents":[]},
		{"id":"review","skill":"review","event":"sessionStart","enabled":true,"disabledAgents":[]}]}`).(*jsondoc.Object)
	f.save(setup)
	check(t, len(f.cursorHooks()) == 3 && len(f.contexts("cursor")) == 3, "%s", jsondoc.Stringify(f.cursorHooks()))
	command := f.cursorHooks()[0].(*jsondoc.Object).String("command")
	same(t, command, "'"+f.home(binaryPath)+"' '-root' '"+f.Root+"' 'hook' 'cursor' 'adhd' 'sessionStart'")

	content := f.output("cursor", "adhd").String("additional_context")
	check(t, strings.Contains(content, "ADHD instructions") && !strings.Contains(content, "name: i-have-adhd"), "%s", content)
	exposed := must[SharedState](t)(f.Snapshot()).Contexts["adhd"]
	same(t, exposed.Content, content)
	same(t, exposed.Path, f.ai("skills/i-have-adhd/SKILL.md"))
	same(t, f.output("claude", "adhd"), parse(t, `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":`+jsondoc.Stringify(content)+`}}`))

	hooks := hooksOf(setup)
	hooks[2].Set("disabledAgents", []any{"cursor"})
	f.save(setup)
	check(t, len(f.cursorHooks()) == 2, "%s", jsondoc.Stringify(f.cursorHooks()))
	same(t, f.output("cursor", "review"), jsondoc.NewObject())
	doc := f.document("hook-context:review")
	must[Content](t)(f.SaveDocument(doc.ID, skillText("review", "Updated Review instructions"), doc.Revision))
	check(t, contains(f.contexts("claude"), "Updated Review instructions") && len(f.contexts("claude")) == 3, "%v", f.contexts("claude"))

	hooks[1].Set("enabled", false)
	f.save(setup)
	check(t, len(f.contexts("cursor")) == 1 && len(f.contexts("claude")) == 2, "opt-outs ignored")
	restarted := NewShared(f.Config)
	restarted.tools = f.tools
	must[SharedState](t)(restarted.Reconcile())
	check(t, len(f.cursorHooks()) == 1, "%s", jsondoc.Stringify(f.cursorHooks()))
}

func TestCustomTextAndSkillReferences(t *testing.T) {
	f := newSharedFixture(t)
	file := f.ai("skills/example/SKILL.md")
	put(t, file, skillText("example", "Original skill instructions"))
	const custom = "---\nKeep this exact text.\n${literal}"
	state := f.save(parse(t, `{"servers":{},"hooks":[
		{"id":"custom-text","text":`+jsondoc.Stringify(custom)+`,"event":"sessionStart","enabled":true,"disabledAgents":[]},
		{"id":"custom-skill","skill":"example","event":"sessionStart","enabled":true,"disabledAgents":["cursor"]}]}`))
	check(t, len(state.Skills) == 1 && state.Skills[0].Name == "example", "%+v", state.Skills)
	check(t, strings.HasSuffix(state.Contexts["custom-text"].Content, custom) && state.Contexts["custom-text"].DocumentID == "", "%+v", state.Contexts)
	check(t, state.Contexts["custom-skill"].DocumentID != "", "%+v", state.Contexts)
	same(t, f.output("cursor", "custom-text").Get("additional_context"), state.Contexts["custom-text"].Content)
	same(t, f.output("cursor", "custom-skill"), jsondoc.NewObject())
	put(t, file, skillText("example", "Updated skill instructions"))
	check(t, slices.ContainsFunc(f.contexts("pi"), func(c string) bool { return strings.HasSuffix(c, "Updated skill instructions") }), "%v", f.contexts("pi"))
	check(t, len(f.cursorHooks()) == 1, "%s", jsondoc.Stringify(f.cursorHooks()))
}

func TestContextSourcesAreCheckedBeforeSaving(t *testing.T) {
	f := newSharedFixture(t)
	setup := parse(t, `{"servers":{},"hooks":[{"id":"custom","skill":"missing","event":"sessionStart","enabled":true}]}`)
	_, before, err := f.source()
	ok(t, err)
	_, err = f.try(setup)
	check(t, isMissing(err), "got %v", err)
	put(t, f.home("outside.md"), "Do not read this outside file")
	link(t, f.home("outside.md"), f.ai("skills/missing/SKILL.md"))
	_, err = f.try(setup)
	rejects(t, err, "resolve inside ai/skills")
	_, after, err := f.source()
	ok(t, err)
	same(t, after, before)
}

func TestHookRejectsUnknownArguments(t *testing.T) {
	f := newSharedFixture(t)
	_, err := HookOutput(f.Root, "droid", "adhd", "SessionStart")
	rejects(t, err, "Use hook")
	put(t, f.file, "broken SECRET")
	_, err = HookOutput(f.Root, "claude", "adhd", "SessionStart")
	rejects(t, err, "could not be loaded")
}

func TestShellQuotingSurvivesTheShell(t *testing.T) {
	const word = `it's $HOME "quoted" ; true`
	output := must[[]byte](t)(exec.Command("/bin/sh", "-c", "printf %s "+shellQuote(word)).Output())
	same(t, string(output), word)
}
