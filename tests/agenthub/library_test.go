package agenthub

import (
	"path/filepath"
	"testing"
)

func TestTheSkillLibraryReportsProblems(t *testing.T) {
	compare(t, func(w *world) {
		w.differs("a list is no header", "yaml: unmarshal errors:\\n  line 1: cannot unmarshal !!seq into map[string]interface {}", "yaml: the header must map names to values.")
		w.differs("a text is no header", "yaml: unmarshal errors:\\n  line 1: cannot unmarshal !!str `text` into map[string]interface {}", "<a list is no header>")
		w.serve()
		for _, skill := range [][2]string{
			{"no-front", "plain"}, {"other-name", skillText("different", "")}, {"numbers", "---\nname: numbers\ndescription: 12\n---\n"},
			{"list", "---\n- a\n---\n"}, {"scalar", "---\ntext\n---\n"}, {"block", "---\nname: block\ndescription: >\n  Folded text\n  over lines\nextra: {a: [1, 2]}\n---\nBody\n"},
			{"literal", "---\nname: literal\ndescription: |-\n  Line one\n    Line two\n---\n"}, {"quoted", "---\nname: \"quoted\"\ndescription: 'It''s'\n---\n"},
			{"escapes", "---\nname: escapes\ndescription: \"Tab \\t and \\u00e9 \\\"q\\\"\"\n---\n"}, {"plain-colon", "---\nname: plain-colon\ndescription: Use when a:b and c#d # comment\n---\n"},
			{"multi", "---\nname: multi\ndescription: first\n  second\n---\n"}, {"crlf", "---\r\nname: crlf\r\ndescription: Windows\r\n---\r\nBody"}, {"open", "---\nname: open\n"},
			{"empty", ""}, {"no-fields", "---\n\n---\n"}, {"bool", "---\nname: bool\ndescription: true\n---\n"}, {"word", "---\nname: word\ndescription: yes\n---\n"}, {"nothing", "---\nname: nothing\ndescription: ~\n---\n"},
			{"anchor", "---\nname: &n anchor\ndescription: *n\n---\n"}, {"tagged", "---\nname: tagged\ndescription: !!str 12\n---\n"}, {"nested", "---\nname: nested\ndescription: ok\nmetadata:\n  tags:\n    - a\n    - b\n  deep: {x: y}\n---\n"},
			{"json", "---\n{\"name\": \"json\", \"description\": \"flow\"}\n---\n"}, {"comment", "---\n# note\nname: comment\ndescription: ok\n---\n"}, {"Upper", skillText("Upper", "")},
			{"spaces", "---\nname: spaces\ndescription: '   '\n---\n"}, {"unicode", "---\nname: unicode\ndescription: Tiếng Việt 😀\n---\n"},
			{"list-text", "---\nname: list-text\ndescription: [a]\n---\n"}, {"hint", "---\nname: hint\ndescription: ok\nargument-hint: \"[a|b]\"\nallowed: Read, Write\n---\n"},
		} {
			w.record("skill %s", skill[0])
			w.put(w.ai("skills/"+skill[0]+"/SKILL.md"), skill[1])
			w.state()
			w.remove(w.ai("skills/" + skill[0]))
		}
		w.mkdir(w.ai("skills/no-file"))
		w.put(w.ai("skills/loose.md"), "x")
		w.state()
		w.put("outside/SKILL.md", skillText("outside", ""))
		w.link("outside", w.ai("skills/outside"))
		w.state()
		w.remove(w.ai("skills/outside"))
		w.must(symlink("example", w.ai("skills/alias")))
		w.state()
		w.remove(w.ai("skills"))
		w.state()
		w.get("/api/shared")
	})
}

// The texts of YAML errors come from the parser, so only the refusal itself is compared.
func TestInvalidFrontmatterIsRefused(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		skill := w.state().text("skills", 0, "documentId")
		for _, header := range []string{"name: [", "name: a\nname: b", "\tname: a", "name: 'open", "a: b: c", "name: *missing", "- a\nname: b", "? [a]: b\n: c", "name: \"\\q\"", "%YAML 9\nname: x"} {
			text := "---\n" + header + "\n---\n"
			if status := w.quietly(func() reply { return w.save(skill, text) }).status; status != 400 {
				w.record("%q was accepted with %d", header, status)
			}
		}
	})
}

// quietly drops what a step records.
func (w *world) quietly(step func() reply) reply {
	at := len(w.transcript)
	result := step()
	w.transcript = w.transcript[:at]
	return result
}

func TestBrokenStateAndManifest(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		for _, manifest := range []string{
			`{"skills":3}`, `{"name":"LX14-AI-Skills","enabled":["example"]}`, `{"name":"LX14-AI-Skills","enabled":[]}`, `{"name":"LX14-AI-Skills","enabled":["missing"]}`,
			`{"name":"LX14-AI-Skills","enabled":"example"}`, `{"name":"LX14-AI-Skills","enabled":[1]}`, `{"name":"LX14-AI-Skills","enabled":null}`, `// note
{"name":"LX14-AI-Skills",}`, `{`, `[]`, ``,
		} {
			w.put(w.ai("skills/manifest.json"), manifest)
			w.state()
			w.save("library:manifest", manifest)
		}
		w.postText("/api/skills/create", newSkill)
		w.put(filepath.Join(w.data, "state.json"), "{broken")
		w.state()
		w.postText("/api/skills/create", newSkill)
		w.post("/api/project/select", object{"path": w.path(".dotfiles")})
	})
}

// refused records only the status of a step whose error text comes from a parser.
func (w *world) refused(step func() reply) {
	w.record("refused with %d", w.quietly(step).status)
}
