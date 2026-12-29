package dotbin

import (
	"fmt"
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
	config := `[accounts.first]
host = "github.com"
user = "one"
[accounts.second]
host = "example.ghe.com"
user = "two"
[routes]
"github.com/team/*" = "first"
"example.ghe.com/team/*" = "second"
`
	m.write(".config/ghx/config.toml", config)
	m.answers("gh auth", t.Name())
	m.answers("gh api --hostname github.com user --jq .login", "one")
	m.answers("gh api --hostname example.ghe.com user --jq .login", "two")
	m.answers("gh repo", "WRITE")
	m.failing = "review --repo github.com/team/bad"
	out, status := m.script("raycast/approve-prs.sh", "https://github.com/team/app/pull/1 https://github.com/team/bad/pull/2\nhttps://example.ghe.com/team/app/pull/3")
	equal(t, status, 1)
	contains(t, m.calls(), "gh pr review --repo github.com/team/app --approve -- 1", "gh pr review --repo example.ghe.com/team/app --approve -- 3")
	contains(t, out, "✅ Approved: https://github.com/team/app/pull/1", "❌ Failed: PR #2", "✅ Approved: https://example.ghe.com/team/app/pull/3")

	for _, fail := range []bool{false, true} {
		m = newMachine(t)
		m.write(".config/ghx/config.toml", config)
		m.answers("gh auth", t.Name())
		m.answers("gh api", "one")
		m.answers("gh repo", "WRITE")
		want := 0
		if fail {
			m.failing = "review --repo github.com/team/app --approve -- 5"
			want = 1
		}
		message := strings.Repeat("Nhờ review giúp ", 300) + "https://example.org/team/app/pull/99\n"
		for i := 1; i <= 10; i++ {
			message += fmt.Sprintf("• [PR %d](https://github.com/team/app/pull/%d/changes?tab=files)\n", i, i)
		}
		message += "<https://github.com/team/app/pull/1|duplicate> https://github.com/team/app/issues/20"
		_, status := m.script("raycast/approve-prs.sh", message)
		equal(t, status, want)
		calls := m.calls()
		equal(t, strings.Count(calls, "gh pr review "), 10)
		for i := 1; i <= 10; i++ {
			equal(t, strings.Count(calls, fmt.Sprintf("gh pr review --repo github.com/team/app --approve -- %d\n", i)), 1)
		}
	}

	m = newMachine(t)
	m.write(".config/ghx/config.toml", strings.Replace(config, "[routes]", "[accounts.project]\nhost = \"github.com\"\nuser = \"project\"\ntoken_file = \"~/project-token\"\n[routes]\n\"github.com/team/app\" = \"project\"", 1))
	m.answers("gh api", "project")
	m.answers("gh repo", "WRITE")
	_, status = m.script("scripts/ghx", "approve", "https://github.com/team/app/pull/4")
	equal(t, status, 1)
	equal(t, m.calls(), "")
	m.write("project-token", t.Name())
	_, status = m.script("scripts/ghx", "approve", "https://github.com/team/app/pull/4")
	equal(t, status, 0)
	lacks(t, m.calls(), "gh auth")
	contains(t, m.calls(), "gh pr review --repo github.com/team/app --approve -- 4")

	m = newMachine(t)
	m.write(".config/ghx/config.toml", config)
	m.answers("gh auth", t.Name())
	m.answers("gh api", "wrong")
	_, status = m.script("scripts/ghx", "approve", "https://github.com/team/app/pull/1 https://github.com/unknown/app/pull/2 https://github.com/team/app/pull/--help")
	equal(t, status, 1)
	equal(t, strings.Count(m.calls(), "gh auth"), 1)
	lacks(t, m.calls(), "gh pr review")

	m = newMachine(t)
	_, status = m.script("raycast/approve-backstage.sh", " ")
	equal(t, status, 2)
	equal(t, m.calls(), "")
	_, status = m.script("raycast/approve-backstage.sh", "one two")
	equal(t, status, 0)
	equal(t, m.calls(), "backstage-regask approve one\nbackstage-regask approve two\n")
}
