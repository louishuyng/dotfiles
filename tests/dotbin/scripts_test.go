package dotbin

import (
	"path/filepath"
	"strings"
	"testing"
)

// script runs a file of scripts/ or raycast/ as it is, through its #! line.
func (m *machine) script(path string, args ...string) (string, int) {
	m.t.Helper()
	file, err := filepath.Abs("../../" + path)
	check(m.t, err)
	return m.run(file, args...)
}

func TestAppOpensThePickedApp(t *testing.T) {
	m := newMachine(t)
	m.picks("Google Chrome\n")
	_, status := m.script("scripts/app")
	equal(t, status, 0)
	contains(t, m.calls(), "open /Applications/Google Chrome.app\n")

	m = newMachine(t)
	_, status = m.script("scripts/app")
	equal(t, status, 130)
	lacks(t, m.calls(), "open ")
}

func TestBetterBranchCountsCommitsAgainstMain(t *testing.T) {
	m := newMachine(t, "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@b", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@b")
	_, status := m.script("scripts/better_branch")
	equal(t, status, 2)
	for _, step := range []string{
		"init -q -b main", "commit -q --allow-empty -m one", "switch -q -c fix/a", "commit -q --allow-empty -m two",
		"commit -q --allow-empty -m three", "switch -q main", "commit -q --allow-empty -m four", "config branch.fix/a.description note",
	} {
		if out, status := m.run("/usr/bin/git", strings.Fields(step)...); status != 0 {
			t.Fatalf("git %s: %s", step, out)
		}
	}
	out, _ := m.script("scripts/better_branch")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	equal(t, len(lines), 3)
	contains(t, lines[2], "m2     ", "m1      ", "mfix/a        ", " ago", "mnote")
}

func TestToggleDockHidesAndRestores(t *testing.T) {
	for answer, wants := range map[string][]string{
		"0\n": {"autohide -bool true\n", "autohide-delay -float 1000\n"},
		"1\n": {"autohide -bool false\n", "defaults delete com.apple.dock autohide-delay\n"},
	} {
		m := newMachine(t)
		m.answers("defaults read", answer)
		_, status := m.script("scripts/toggle-dock")
		equal(t, status, 0)
		contains(t, m.calls(), wants...)
		equal(t, strings.HasSuffix(m.calls(), "\nkillall Dock\n"), true)
	}
}

func TestApproveReportsEveryTarget(t *testing.T) {
	m := newMachine(t)
	m.failing = "x/bad"
	out, status := m.script("raycast/approve-prs.sh", "https://x/1  https://x/bad\nhttps://x/3")
	equal(t, status, 1)
	equal(t, m.calls(), "gh pr review --approve -- https://x/1\ngh pr review --approve -- https://x/bad\ngh pr review --approve -- https://x/3\n")
	contains(t, out, "✅ Approved: https://x/1", "❌ Failed: https://x/bad", "✅ Approved: https://x/3")

	m = newMachine(t)
	_, status = m.script("raycast/approve-backstage.sh", " ")
	equal(t, status, 2)
	equal(t, m.calls(), "")
	_, status = m.script("raycast/approve-backstage.sh", "one two")
	equal(t, status, 0)
	equal(t, m.calls(), "backstage-regask approve one\nbackstage-regask approve two\n")
}
