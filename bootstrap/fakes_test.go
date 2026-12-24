package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var (
	// The commands that change files are the real ones: every test gives them a home of its own.
	realCommands = []string{"mkdir", "ln", "mv", "cp"}
	fakeCommands = []string{
		"apt-get", "atuin", "brew", "defaults", "fish", "gh", "git", "launchctl", "mise", "nvim",
		"pacman", "pnpm", "sketchybar", "stylua", "sudo", "uname", "zoxide",
	}
	quiet = []string{"apt-get", "atuin", "nvim", "pacman", "uname", "zoxide"}
)

// TestMain lets this binary stand in for bootstrap and for every command it calls, by the name it is started with.
func TestMain(m *testing.M) {
	name := filepath.Base(os.Args[0])
	switch {
	case name == "bootstrap":
		main()
	case slices.Contains(realCommands, name) || slices.Contains(fakeCommands, name):
		os.Exit(fake(name, os.Args[1:]))
	default:
		os.Exit(m.Run())
	}
}

func fake(name string, args []string) int {
	call := name + " " + strings.Join(args, " ")
	if slices.Contains(fakeCommands, name) && !slices.Contains(quiet, name) {
		log, err := os.OpenFile(os.Getenv("COMMAND_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			panic(err)
		}
		fmt.Fprintln(log, call)
	}
	for failing := range strings.SplitSeq(os.Getenv("FAKE_FAILURES"), ",") {
		if failing != "" && strings.HasPrefix(call, failing) {
			return 19
		}
	}
	switch name {
	case "uname":
		fmt.Println(os.Getenv("FAKE_OS"))
	case "atuin", "zoxide":
		fmt.Printf("# %s init\n", name)
	case "mkdir", "ln", "mv", "cp":
		command := exec.Command("/bin/"+name, args...)
		command.Stderr = os.Stderr
		if command.Run() != nil {
			return 1
		}
	}
	return 0
}

// machine is a temporary home with fake commands.
type machine struct {
	t        *testing.T
	repo     string
	home     string
	config   string
	state    string
	cache    string
	os       string
	failures string
}

func newMachine(t *testing.T) *machine {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	m := &machine{
		t:      t,
		repo:   filepath.Dir(here),
		home:   root + "/home",
		config: root + "/config with spaces",
		state:  root + "/state",
		cache:  root + "/cache",
		os:     "Darwin",
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	m.folder(root + "/bin")
	m.folder(m.home)
	for _, name := range slices.Concat(realCommands, fakeCommands, []string{"bootstrap"}) {
		m.symlink(self, root+"/bin/"+name)
	}
	return m
}

func (m *machine) root() string { return filepath.Dir(m.home) }

// run starts bootstrap in the repository, and returns what it printed and whether it succeeded.
func (m *machine) run(args ...string) (string, bool) {
	m.t.Helper()
	command := exec.Command(m.root()+"/bin/bootstrap", args...)
	command.Dir = m.repo + "/bootstrap"
	command.Env = []string{
		"PATH=" + m.root() + "/bin",
		"HOME=" + m.home,
		"XDG_CONFIG_HOME=" + m.config,
		"XDG_STATE_HOME=" + m.state,
		"XDG_CACHE_HOME=" + m.cache,
		"COMMAND_LOG=" + m.root() + "/commands",
		"FAKE_OS=" + m.os,
		"FAKE_FAILURES=" + m.failures,
	}
	out, err := command.CombinedOutput()
	return string(out), err == nil
}

func (m *machine) passes(args ...string) string {
	m.t.Helper()
	out, ok := m.run(args...)
	if !ok {
		m.t.Fatalf("bootstrap %v failed:\n%s", args, out)
	}
	return out
}

func (m *machine) fails(args ...string) string {
	m.t.Helper()
	out, ok := m.run(args...)
	if ok {
		m.t.Fatalf("bootstrap %v succeeded, expected a failure:\n%s", args, out)
	}
	return out
}

func (m *machine) calls() string {
	text, _ := os.ReadFile(m.root() + "/commands")
	return string(text)
}

func (m *machine) folder(path string) {
	m.t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		m.t.Fatal(err)
	}
}

func (m *machine) write(path, text string) {
	m.t.Helper()
	m.folder(filepath.Dir(path))
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		m.t.Fatal(err)
	}
}

func (m *machine) symlink(source, target string) {
	m.t.Helper()
	if err := os.Symlink(source, target); err != nil {
		m.t.Fatal(err)
	}
}

func (m *machine) remove(path string) {
	m.t.Helper()
	if err := os.Remove(path); err != nil {
		m.t.Fatal(err)
	}
}

// saved finds a path in the only backup that has it.
func (m *machine) saved(path string) string {
	m.t.Helper()
	found, _ := filepath.Glob(m.state + "/dotfiles-bootstrap/backups/*/" + strings.TrimPrefix(path, "/"))
	if len(found) != 1 {
		m.t.Fatalf("%d backups of %s, expected 1", len(found), path)
	}
	return found[0]
}

func (m *machine) backups() int {
	found, _ := filepath.Glob(m.state + "/dotfiles-bootstrap/backups/*")
	return len(found)
}

func expectText(t *testing.T, path, want string) {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil || strings.TrimSpace(string(text)) != want {
		t.Errorf("%s holds %q (%v), expected %q", path, text, err, want)
	}
}

func expectLink(t *testing.T, path, want string) {
	t.Helper()
	if found, _ := os.Readlink(path); found != want {
		t.Errorf("%s links to %q, expected %q", path, found, want)
	}
}

func expectOutput(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
}

func expectMissing(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if _, err := os.Lstat(path); err == nil {
			t.Errorf("%s exists", path)
		}
	}
}
