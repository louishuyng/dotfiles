package hub

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

// serveFakeCodex answers like `codex app-server` and logs each request. Remote skills stay
// hidden until their plugin is read, and replies arrive out of order.
func serveFakeCodex(log string) {
	file, _ := os.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	lines := bufio.NewScanner(os.Stdin)
	read := map[string]bool{}
	for lines.Scan() {
		fmt.Fprintln(file, lines.Text())
		var request struct {
			ID     int
			Method string
			Params struct{ PluginName string }
		}
		json.Unmarshal(lines.Bytes(), &request)
		if request.ID == 0 {
			continue
		}
		result := "{}"
		switch request.Method {
		case "plugin/installed":
			result = `{"marketplaces":[{"name":"remote","path":null,"plugins":[
				{"id":"one@remote","name":"one","installed":true,"enabled":true,"source":{"type":"remote"}},
				{"id":"two@remote","name":"two","installed":true,"enabled":true,"source":{"type":"remote"}},
				{"id":"three@remote","name":"three","installed":false,"enabled":true,"source":{"type":"remote"}}]}]}`
		case "plugin/read":
			read[request.Params.PluginName] = true
		case "skills/list":
			var skills []string
			for _, name := range []string{"one", "two"} {
				if read[name] {
					skills = append(skills, fmt.Sprintf(`{"name":%q,"path":"/%s/SKILL.md","enabled":true,"pluginId":"%s@remote"}`, name, name, name))
				}
			}
			result = `{"data":[{"skills":[` + strings.Join(skills, ",") + `],"errors":[]}]}`
		}
		reply := fmt.Sprintf(`{"id":%d,"result":%s}`, request.ID, strings.ReplaceAll(result, "\n", ""))
		if request.Method == "config/value/write" && os.Getenv("FAKE_CODEX_REFUSE") != "" {
			reply = fmt.Sprintf(`{"id":%d,"error":{"code":-32601,"message":"unsupported method"}}`, request.ID)
		}
		go func() {
			time.Sleep(time.Duration(request.ID%2) * 10 * time.Millisecond)
			fmt.Println(reply)
		}()
	}
}

type codexFixture struct {
	*CodexClient
	log string
	t   *testing.T
}

func newCodexFixture(t *testing.T, config string) codexFixture {
	t.Helper()
	home := t.TempDir()
	put(t, filepath.Join(home, ".codex/config.toml"), config)
	log := filepath.Join(home, "requests")
	t.Setenv("FAKE_CODEX_LOG", log)
	client := &CodexClient{Home: home, Executable: must[string](t)(os.Executable())}
	t.Cleanup(client.Close)
	return codexFixture{client, log, t}
}

func (f codexFixture) requests() (methods []string, last *jsondoc.Object) {
	f.t.Helper()
	for line := range strings.Lines(text(f.t, f.log)) {
		last = must[*jsondoc.Object](f.t)(jsondoc.ParseObject(line))
		methods = append(methods, last.String("method"))
	}
	return methods, last
}

func TestCatalogueLoadsRemoteSkills(t *testing.T) {
	f := newCodexFixture(t, "")
	catalogue := must[Catalogue](t)(f.Catalogue(true))
	check(t, len(catalogue.Skills) == 2 && catalogue.Skills[0].Enabled && catalogue.Skills[1].Enabled, "%+v", catalogue.Skills)
	check(t, len(catalogue.Plugins) == 2 && catalogue.Plugins[0].ID == "one@remote" && catalogue.Plugins[0].Marketplace == "remote", "%+v", catalogue.Plugins)
	check(t, len(catalogue.Warnings) == 0, "%v", catalogue.Warnings)
}

func TestPluginOverrideDisablesItsSkills(t *testing.T) {
	f := newCodexFixture(t, "[plugins.\"one@remote\"]\nenabled = false\n")
	catalogue := must[Catalogue](t)(f.Catalogue(true))
	check(t, !catalogue.Plugins[0].Enabled && catalogue.Plugins[1].Enabled, "%+v", catalogue.Plugins)
	for _, skill := range catalogue.Skills {
		check(t, skill.Enabled == (skill.Name == "two"), "%+v", skill)
	}
}

func TestPluginInventoryDoesNotLoadSkills(t *testing.T) {
	f := newCodexFixture(t, "[plugins.\"one@remote\"]\nenabled = false\n")
	catalogue := must[Catalogue](t)(f.Catalogue(false))
	check(t, len(catalogue.Skills) == 0 && !catalogue.Plugins[0].Enabled && catalogue.Plugins[1].Enabled, "%+v", catalogue)
	methods, _ := f.requests()
	same(t, strings.Join(methods, " "), "initialize initialized plugin/installed")
}

func TestLibraryPreferencesKeepUnrelatedOnes(t *testing.T) {
	f := newCodexFixture(t, `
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
[[skills.config]]
path = "/library/archify/SKILL.md"
enabled = false
`)
	ok(t, f.SetLibrarySkills([]SkillPreference{{"/library/archify/SKILL.md", true}, {"/library/caveman/SKILL.md", false}}))
	_, last := f.requests()
	same(t, last.Get("params"), parse(t, `{"edits":[{"keyPath":"skills.config","mergeStrategy":"replace","value":[
		{"path":"/remote/SKILL.md","enabled":false},
		{"name":"unrelated","enabled":false},
		{"path":"/library/archify/SKILL.md","enabled":true},
		{"path":"/library/caveman/SKILL.md","enabled":false}]}]}`))
	check(t, f.connection == nil, "the process outlived the write")
	ok(t, f.SetLibrarySkills(nil))
	_, last = f.requests()
	same(t, last.Object("params").Array("edits")[0].(*jsondoc.Object).Get("value"), parse(t, `[
		{"path":"/remote/SKILL.md","enabled":false},
		{"name":"unrelated","enabled":false},
		{"path":"/library/archify/SKILL.md","enabled":false}]`))
}

func TestLibraryPreferencesRejectInvalidInput(t *testing.T) {
	f := newCodexFixture(t, "secret = \"private-fixture\"\nbroken = ??")
	for _, skills := range [][]SkillPreference{
		{{"relative/SKILL.md", true}},
		{{"/library/README.md", true}},
		{{"/library/SKILL.md", true}, {"/library/SKILL.md", false}},
	} {
		rejects(t, f.SetLibrarySkills(skills), "Library skill")
	}
	err := f.SetLibrarySkills([]SkillPreference{{"/library/SKILL.md", true}})
	rejects(t, err, "could not be read or parsed")
	check(t, !strings.Contains(err.Error(), "private-fixture"), "error quotes the file")
	check(t, !exists(f.log), "the process started before validation")
	malformed := newCodexFixture(t, "[skills]\nconfig = \"invalid\"\n")
	rejects(t, malformed.SetLibrarySkills(nil), "must be a list")
}

func TestPluginWritesReconnectAndReportErrors(t *testing.T) {
	f := newCodexFixture(t, "")
	ok(t, f.SetPlugin("one@remote", false))
	_, last := f.requests()
	same(t, last.Get("params"), parse(t, `{"keyPath":"plugins.\"one@remote\".enabled","value":false,"mergeStrategy":"upsert"}`))
	rejects(t, f.SetPlugin("invalid", true), "catalogue ID")
	t.Setenv("FAKE_CODEX_REFUSE", "1")
	rejects(t, f.SetPlugin("one@remote", true), "unsupported method")
}

func TestMissingExecutableIsReported(t *testing.T) {
	f := newCodexFixture(t, "")
	client := &CodexClient{Home: f.Home, Executable: filepath.Join(f.Home, "missing")}
	_, err := client.Catalogue(true)
	rejects(t, err, "executable was not found")
}

func TestCrashedServerIsReported(t *testing.T) {
	f := newCodexFixture(t, "")
	client := &CodexClient{Home: f.Home, Executable: "/usr/bin/false"}
	_, err := client.Catalogue(true)
	rejects(t, err, "Codex app-server")
}
