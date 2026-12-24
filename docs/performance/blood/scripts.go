package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const herdrFake = `#!/bin/sh
case "$1 $2" in
  "workspace list") echo '{"result":{"workspaces":[{"workspace_id":"w1","label":"work"}]}}' ;;
  "pane list") echo '{"result":{"panes":[{"pane_id":"w1:p1","tab_id":"w1:5","focused":true,"cwd":"/code/api"},{"pane_id":"w1:p2","tab_id":"w1:5","focused":false,"cwd":"/code/web"}]}}' ;;
  "tab create") echo '{"result":{"tab":{"tab_id":"w1:6"}}}' ;;
  "pane split") echo '{"result":{"pane":{"pane_id":"w1:p3"}}}' ;;
  "tab list") cat %q ;;
  *) echo '{"result":{}}' ;;
esac
`

const herdrAppFake = `#!/bin/sh
[ "$1" = status ] && echo '{"focused_pane":"p2"}'
exit 0
`

// scriptCases times the shell scripts of -ref against the commands that replaced them. The
// terminals they talk to are stand-ins, so only the script's own work is measured.
func scriptCases(work, dotbin string) []*benchCase {
	old := func(path string, args ...string) command {
		return command{filepath.Join(work, "old/terminals", path), args}
	}
	new := func(args ...string) command { return command{dotbin, args} }
	folder := filepath.Join(work, "home/code/api")
	scriptFixture(work)
	return []*benchCase{
		{Label: "Project list, 250 folders", Before: old("sesh/sesh-picker.sh", "--list"), After: new("projects", "--list")},
		{Label: "Open a project", Before: old("sesh/sesh-picker.sh", "--route", folder), After: new("projects", "--route", folder)},
		{Label: "Move a Herdr tab", Before: old("herdr/scripts/tab-move.sh", "left", "--dry-run"), After: new("herdr", "tab-move", "left", "--dry-run")},
		{Label: "Swap Herdr panes", Before: old("herdr/scripts/pane-swap.sh", "next", "--dry-run"), After: new("herdr", "pane-swap", "next", "--dry-run")},
		{Label: "Resize a Herdr app pane", Before: old("herdr-app/scripts/pane-resize.sh", "left"), After: new("app", "resize", "left")},
	}
}

func scriptFixture(work string) {
	bin := filepath.Join(work, "bin")
	home := filepath.Join(work, "home")
	write(filepath.Join(bin, "herdr"), fmt.Sprintf(herdrFake, filepath.Join(work, "tabs.json")), 0o755)
	write(filepath.Join(bin, "herdr-app"), herdrAppFake, 0o755)
	var folders strings.Builder
	for i := range 250 {
		fmt.Fprintf(&folders, "/code/group-%d/project-%d\n", i%9, i)
	}
	write(filepath.Join(work, "folders"), folders.String(), 0o644)
	write(filepath.Join(bin, "zoxide"), fmt.Sprintf("#!/bin/sh\ncat %q\n", filepath.Join(work, "folders")), 0o755)
	write(filepath.Join(home, ".config/sesh/sesh.toml"), "[[session]]\nname = \"work\"\npath = \"~/code\"\n", 0o644)
	write(filepath.Join(home, ".local/state/herdr-core/default/docs.json"),
		`{"herdr-app":{"value":{"spaces":[{"tabs":[{"root":{"id":"r","type":"row","children":[{"id":"p1"},{"id":"p2"}]}}]}]}}}`, 0o644)
	check(os.Setenv("HERDR_ENV", "1"))
	check(os.Unsetenv("TMUX"))
}
