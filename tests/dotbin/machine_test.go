// Runs the built dotbin ($DOTBIN, else ~/.local/bin/dotbin) in a temporary home against stand-in commands.
package dotbin

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

var (
	dotbin = cmp.Or(os.Getenv("DOTBIN"), os.Getenv("HOME")+"/.local/bin/dotbin")
	fakes  = []string{
		"backstage-regask", "defaults", "docker", "fzf", "gh", "gum", "killall", "lsappinfo", "media-control", "open", "pgrep", "rex", "sesh",
		"sketchybar", "spaceman", "tailscale", "timeout", "tmux", "zoxide",
	}
)

// TestMain lets this binary stand in for every command dotbin calls, by the name it is started with.
func TestMain(m *testing.M) {
	if folder := os.Getenv("FAKES"); folder != "" {
		os.Exit(fake(folder, filepath.Base(os.Args[0]), os.Args[1:]))
	}
	os.Exit(m.Run())
}

// fake logs its call, then answers with the text a test left under the whole call, "NAME ARG", or "NAME".
func fake(folder, name string, args []string) int {
	call := name + " " + strings.Join(args, " ")
	earlier, _ := os.ReadFile(folder + "/calls")
	log, err := os.OpenFile(folder+"/calls", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	fmt.Fprintln(log, call)
	for failing := range strings.SplitSeq(os.Getenv("FAILING"), ",") {
		if failing != "" && strings.Contains(call, failing) {
			return 8
		}
	}
	if name == "fzf" {
		return fakePicker(folder, strings.Count("\n"+string(earlier), "\nfzf "))
	}
	for _, key := range []string{strings.TrimSpace(call), name + " " + strings.Join(args[:min(1, len(args))], ""), name} {
		if answer, err := os.ReadFile(folder + "/" + key); err == nil {
			fmt.Print(string(answer))
			break
		}
	}
	return 0
}

// fakePicker gives the next answer of the test, and is cancelled when there are none left.
func fakePicker(folder string, round int) int {
	rows, _ := io.ReadAll(os.Stdin)
	_ = os.WriteFile(folder+"/rows", rows, 0o600)
	answer, err := os.ReadFile(folder + "/fzf " + strconv.Itoa(round))
	if err != nil {
		return 130
	}
	fmt.Print(string(answer))
	return 0
}

type machine struct {
	t       *testing.T
	home    string
	fakes   string
	env     []string
	failing string
}

func newMachine(t *testing.T, env ...string) *machine {
	t.Helper()
	if _, err := os.Stat(dotbin); err != nil {
		t.Skipf("no dotbin at %s", dotbin)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	check(t, err)
	self, err := os.Executable()
	check(t, err)
	m := &machine{t: t, home: root + "/home", fakes: root + "/fakes", env: env}
	check(t, os.MkdirAll(m.fakes, 0o755))
	check(t, os.MkdirAll(m.home+"/.local/bin", 0o755))
	check(t, os.MkdirAll(root+"/bin", 0o755))
	check(t, os.Symlink(dotbin, m.home+"/.local/bin/dotbin"))
	for _, name := range fakes {
		check(t, os.Symlink(self, root+"/bin/"+name))
	}
	return m
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// answers sets what a stand-in prints, for its name, its name and first argument, or its whole call.
func (m *machine) answers(call, text string) {
	m.t.Helper()
	check(m.t, os.WriteFile(m.fakes+"/"+call, []byte(text), 0o600))
}

func (m *machine) picks(answers ...string) {
	for i, answer := range answers {
		m.answers("fzf "+strconv.Itoa(i), answer)
	}
}

func (m *machine) write(path, text string) {
	m.t.Helper()
	check(m.t, os.MkdirAll(filepath.Dir(m.home+"/"+path), 0o755))
	check(m.t, os.WriteFile(m.home+"/"+path, []byte(text), 0o600))
}

// run starts a program and returns what it printed and its exit status.
func (m *machine) run(program string, args ...string) (string, int) {
	m.t.Helper()
	return m.runWith("", program, args...)
}

func (m *machine) runWith(input, program string, args ...string) (string, int) {
	m.t.Helper()
	var out bytes.Buffer
	cmd := exec.Command(program, args...)
	cmd.Dir = m.home
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.Env = append([]string{
		"HOME=" + m.home, "TMPDIR=" + m.home, "PATH=" + filepath.Dir(m.home) + "/bin:/usr/bin:/bin:/usr/sbin",
		"FAKES=" + m.fakes, "FAILING=" + m.failing, "GIT_CONFIG_GLOBAL=/dev/null",
	}, m.env...)
	err := cmd.Run()
	if _, ended := errors.AsType[*exec.ExitError](err); err != nil && !ended {
		m.t.Fatal(err)
	}
	return out.String(), cmd.ProcessState.ExitCode()
}

// dotbin runs a command that must succeed.
func (m *machine) dotbin(args ...string) string {
	m.t.Helper()
	out, status := m.run(dotbin, args...)
	if status != 0 {
		m.t.Fatalf("dotbin %v: exit %d\n%s", args, status, out)
	}
	return out
}

func (m *machine) calls() string {
	text, _ := os.ReadFile(m.fakes + "/calls")
	return string(text)
}

func (m *machine) forget() { _ = os.Remove(m.fakes + "/calls") }

// eventually waits for a call from a command dotbin does not wait for.
func (m *machine) eventually(call string) {
	m.t.Helper()
	for range 50 {
		if strings.Contains(m.calls(), call) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	m.t.Errorf("no %q in:\n%s", call, m.calls())
}

func equal[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, expected %v", got, want)
	}
}

func contains(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in:\n%s", want, text)
		}
	}
}

func lacks(t *testing.T, text string, unwanted ...string) {
	t.Helper()
	for _, part := range unwanted {
		if strings.Contains(text, part) {
			t.Errorf("unexpected %q in:\n%s", part, text)
		}
	}
}
