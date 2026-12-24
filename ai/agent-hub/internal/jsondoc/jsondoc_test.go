package jsondoc

import (
	"strings"
	"testing"
)

func object(t *testing.T, text string) *Object {
	t.Helper()
	value, err := ParseObject(text)
	if err != nil {
		t.Fatalf("parse %q: %v", text, err)
	}
	return value
}

func TestEditKeepsCommentsAndOrder(t *testing.T) {
	cases := []struct {
		name, text string
		path       []string
		value      any
		want       string
	}{
		{"replace", "{\n  // keep\n  \"b\": 1,\n  \"a\": 2\n}\n", []string{"b"}, true, "{\n  // keep\n  \"b\": true,\n  \"a\": 2\n}\n"},
		{"append", "{\n  \"b\": 1 // keep\n}\n", []string{"a"}, "x", "{\n  \"b\": 1,\n  \"a\": \"x\" // keep\n}\n"},
		{"nested", "{\n  \"b\": {\n    \"c\": 1\n  }\n}\n", []string{"b", "c"}, "x", "{\n  \"b\": {\n    \"c\": \"x\"\n  }\n}\n"},
		{"missing parent", "{}", []string{"b", "c"}, true, "{\n  \"b\": {\n    \"c\": true\n  }\n}"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Edit(c.text, c.path, c.value)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestParseAcceptsJSONCAndRejectsTheRest(t *testing.T) {
	for _, text := range []string{`{"a":1,}`, "// note\n{\"a\":1}", "{/* note */}", `{"a":[1,2,],}`} {
		if _, err := ParseObject(text); err != nil {
			t.Errorf("%q: %v", text, err)
		}
	}
	for _, text := range []string{"", "[]", `{"a":}`, `{"a":1`, `{"a" 1}`, `{a:1}`, "{} x", `{"a":01}`} {
		if _, err := ParseObject(text); err == nil {
			t.Errorf("%q was accepted", text)
		}
	}
}

const config = `# personal
model = "x" # keep

[mcp_servers.old]
command = "gone"

[mcp_servers.old.env]
A = "1"

[projects."/tmp/a.b"]
trust = true
`

func TestReplaceMCPServersKeepsOtherTables(t *testing.T) {
	servers := object(t, `{"my.server":{"command":"node","args":["a \"b\"","c"]}}`)
	got, err := ReplaceMCPServers(config, servers)
	if err != nil {
		t.Fatal(err)
	}
	for _, kept := range []string{"# personal", `model = "x" # keep`, `[projects."/tmp/a.b"]`, "trust = true"} {
		if !strings.Contains(got, kept) {
			t.Errorf("lost %q in\n%s", kept, got)
		}
	}
	parsed, err := ParseTOML(got)
	if err != nil {
		t.Fatal(err)
	}
	if found := parsed.Get("mcp_servers"); !Equal(found, servers) {
		t.Errorf("servers are %s", Stringify(found))
	}
}

func TestReplaceMCPServersRemovesTheLastServer(t *testing.T) {
	got, err := ReplaceMCPServers(config, NewObject())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "mcp_servers") || !strings.Contains(got, "trust = true") {
		t.Errorf("got\n%s", got)
	}
}

func TestReplaceMCPServersRefusesAnInlineTable(t *testing.T) {
	_, err := ReplaceMCPServers("mcp_servers = { old = { command = \"x\" } }\n", object(t, `{"a":{"command":"b"}}`))
	if err == nil || !strings.Contains(err.Error(), "Cannot safely edit") {
		t.Errorf("error is %v", err)
	}
}
