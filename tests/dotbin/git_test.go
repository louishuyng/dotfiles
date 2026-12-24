package dotbin

import (
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

const gitHooksOff = "core.hooksPath=/dev/null"

func newRepo(t *testing.T) *machine {
	t.Helper()
	m := newMachine(t, "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@b", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@b")
	m.git("init", "-q", "-b", "main")
	m.git("commit", "-q", "--allow-empty", "-m", "one")
	return m
}

func (m *machine) git(args ...string) string {
	m.t.Helper()
	out, status := m.run("/usr/bin/git", append([]string{"-c", gitHooksOff}, args...)...)
	if status != 0 {
		m.t.Fatalf("git %v: %s", args, out)
	}
	return strings.TrimSpace(out)
}

func TestTicketBranchAndCommit(t *testing.T) {
	m := newRepo(t)
	m.answers("gum input", "Fix The Login \n")
	_, status := m.script("scripts/gbre", "1234")
	equal(t, status, 0)
	equal(t, m.git("branch", "--show-current"), "REG-1234-fix-the-login")

	m.answers("gum choose", "feat\n")
	m.answers("gum input", "feat: [REG-1234] add a guard\n")
	m.answers("gum write", "Because.\n")
	m.git("config", "commit.gpgsign", "false")
	m.write("file", "x")
	m.git("add", "file")
	_, status = m.script("scripts/gcre")
	equal(t, status, 0)
	contains(t, m.calls(), "gum input --value feat: [REG-1234]  --placeholder")
	equal(t, m.git("log", "-1", "--format=%s|%b"), "feat: [REG-1234] add a guard|Because.")
}

func TestCancellingGumChangesNothing(t *testing.T) {
	m := newRepo(t)
	m.failing = "gum "
	for _, name := range []string{"gbre", "gcre", "gccp"} {
		_, status := m.script("scripts/" + name)
		equal(t, status, 130)
	}
	equal(t, m.git("branch", "--format=%(refname:short)"), "main")
	equal(t, m.git("rev-list", "--count", "HEAD"), "1")
}

func TestWalkingCommitsReturnsToTheBranch(t *testing.T) {
	m := newRepo(t)
	m.git("commit", "-q", "--allow-empty", "-m", "two")
	m.git("commit", "-q", "--allow-empty", "-m", "three")
	m.git("branch", "other")
	for _, step := range []struct{ command, subject, branch string }{
		{"gcprev", "two", ""}, {"gcprev", "one", ""}, {"gcnext", "two", ""}, {"gcnext", "three", "main"},
	} {
		_, status := m.script("scripts/" + step.command)
		equal(t, status, 0)
		equal(t, m.git("log", "-1", "--format=%s"), step.subject)
		equal(t, m.git("branch", "--show-current"), step.branch)
	}
	out, status := m.script("scripts/gcnext")
	equal(t, status, 0)
	contains(t, out, "already at tip of main")
	m.git("checkout", "-q", "--detach", "HEAD~2")
	_, status = m.script("scripts/gcprev")
	equal(t, status, 2)
}

func TestReleasePicksTagsInVersionOrder(t *testing.T) {
	m := newRepo(t)
	m.git("init", "-q", "--bare", "remote.git")
	m.git("remote", "add", "origin", m.home+"/remote.git")
	m.git("push", "-q", "origin", "main:release/preprod")
	for _, version := range []string{"2", "10"} {
		m.write("file"+version, version)
		m.git("add", "file"+version)
		m.git("commit", "-q", "-m", "change "+version)
		m.git("tag", "REG-7."+version)
	}
	m.git("push", "-q", "--tags", "origin")
	m.answers("gum input", "REG-7\n")
	m.answers("gum choose", "preprod\n")
	out, status := m.script("scripts/gccp")
	equal(t, status, 0)
	contains(t, out, "  - REG-7.2\n  - REG-7.10\n")
	equal(t, m.git("log", "--format=%s", "origin/cherry-pick-REG-7-to-preprod"), "change 10\nchange 2\none")
	contains(t, m.calls(), "gh pr create --base release/preprod --head cherry-pick-REG-7-to-preprod --title chore: [REG-7] cherry pick to preprod --body Cherry-picks")
}

func TestKillPortStopsTheListener(t *testing.T) {
	if os.Getenv("LISTEN") != "" {
		listener, err := net.Listen("tcp", "127.0.0.1:"+os.Getenv("LISTEN"))
		check(t, err)
		_, _ = listener.Accept()
		return
	}
	m := newMachine(t)
	_, status := m.script("scripts/kill-port", "99999")
	equal(t, status, 2)

	free, err := net.Listen("tcp", "127.0.0.1:0")
	check(t, err)
	port := strconv.Itoa(free.Addr().(*net.TCPAddr).Port)
	check(t, free.Close())
	out, status := m.script("scripts/kill-port", port)
	equal(t, status, 0)
	contains(t, out, "No TCP listener found on port "+port)

	server := exec.Command(os.Args[0], "-test.run=^TestKillPortStopsTheListener$")
	server.Env = append(os.Environ(), "LISTEN="+port)
	check(t, server.Start())
	defer func() { _ = server.Process.Kill() }()
	for range 50 {
		if out, _ = m.script("scripts/kill-port", port); strings.HasPrefix(out, "Sent") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	contains(t, out, "Sent SIGTERM to TCP port "+port+" listener(s): "+strconv.Itoa(server.Process.Pid))
	contains(t, server.Wait().Error(), "signal: terminated")
}
