package hub

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanAddressOnlyTakesOverItsOwnProxy(t *testing.T) {
	const folder = "/Users/example/Agent Hub & data/portless"
	job := loginJob{label: systemProxyLabel, arguments: []string{"node", "portless"}, directory: "/tmp", environment: [][2]string{{"PORTLESS_STATE_DIR", folder}}, logs: "/tmp"}
	content := job.plist()
	check(t, ownsProxy(content, folder), "own proxy not recognised")
	check(t, !ownsProxy(content, folder+"/other"), "other folder accepted")
	check(t, !ownsProxy(strings.Replace(content, "PORTLESS_STATE_DIR", "OTHER_STATE_DIR", 1), folder), "other variable accepted")
	check(t, !ownsProxy("", folder), "empty file accepted")
}

func TestLoginJobIsAValidPropertyList(t *testing.T) {
	if _, err := exec.LookPath("plutil"); err != nil {
		t.Skip("plutil is macOS only")
	}
	job := loginJob{label: appLabel, arguments: []string{"a & b", "<c>", `"d"`}, directory: "/tmp", environment: [][2]string{{"PATH", "/bin"}}, logs: "/tmp"}
	file := filepath.Join(t.TempDir(), "job.plist")
	put(t, file, job.plist())
	output := must[[]byte](t)(exec.Command("plutil", "-extract", "ProgramArguments", "json", "-o", "-", file).Output())
	same(t, parse(t, string(output)), []any{"a & b", "<c>", `"d"`})
}
