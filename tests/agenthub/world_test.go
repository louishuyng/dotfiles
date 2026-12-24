// Runs two Agent Hub binaries against identical temporary homes and compares every reply and
// every file they leave behind: the Go server that Agent Hub had until 2026-12-24, built from Git
// history, and the one in this checkout. The pages, which only the new one has, are tested on their
// own in pages_test.go and forms_test.go. $AGENT_HUB_EXPECTED and $AGENT_HUB_ACTUAL name other binaries.
package agenthub

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

const (
	// The last commit with the Go server.
	expectedCommit = "a8f3d925"
	actualSource   = "../../ai/agent-hub/server"
)

var pinnedCompiler = regexp.MustCompile(`(?m)^ *toolchain: "([0-9.]+)"$`)

var (
	scratch          string
	expected, actual string
	fixtureTime      = time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
)

// TestMain lets this binary stand in for every command Agent Hub calls, by the name it is
// started with.
func TestMain(m *testing.M) {
	if folder := os.Getenv("FAKES"); folder != "" {
		os.Exit(fake(folder, filepath.Base(os.Args[0]), os.Args[1:]))
	}
	os.Exit(run(m))
}

func run(m *testing.M) int {
	folder, err := os.MkdirTemp("", "agent-hub-parity-")
	if err == nil {
		folder, err = filepath.EvalSymlinks(folder)
	}
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(folder)
	scratch = folder
	expected = cmp.Or(os.Getenv("AGENT_HUB_EXPECTED"), filepath.Join(scratch, "expected"))
	actual = cmp.Or(os.Getenv("AGENT_HUB_ACTUAL"), filepath.Join(scratch, "actual"))
	if os.Getenv("AGENT_HUB_EXPECTED") == "" {
		old := filepath.Join(scratch, "old")
		archive := filepath.Join(scratch, "old.tar")
		build("../..", "mkdir", old)
		build("../..", "git", "archive", "-o", archive, expectedCommit, "ai/agent-hub")
		build("../..", "tar", "-xf", archive, "-C", old)
		build(filepath.Join(old, "ai/agent-hub"), "go", "build", "-o", expected, ".")
	}
	if os.Getenv("AGENT_HUB_ACTUAL") == "" {
		blood := compiler()
		build(actualSource, blood, "pkg", "fetch")
		build(actualSource, blood, "build", "hub.main", "--release", "-o", actual)
	}
	return m.Run()
}

// compiler returns the Blood that the server pins, where bootstrap installs it.
func compiler() string {
	manifest, err := os.ReadFile(filepath.Join(actualSource, "package.blood"))
	if err != nil {
		panic(err)
	}
	version := pinnedCompiler.FindSubmatch(manifest)[1]
	return filepath.Join(os.Getenv("HOME"), ".blood/toolchains/v"+string(version), "blood")
}

func build(folder, name string, arguments ...string) {
	command := exec.Command(name, arguments...)
	command.Dir = folder
	if output, err := command.CombinedOutput(); err != nil {
		panic(fmt.Sprintf("%s %v: %v\n%s", name, arguments, err, output))
	}
}

// world is one temporary home and repository with the binary under test.
type world struct {
	t                *testing.T
	base, binary     string
	home, root, data string
	environment      []string
	server           *server
	transcript       []string
	start            time.Time
	secrets          []string
	allowed          []allowance
}

// compare plays a scenario once per binary, in the same folder, so every path and hash agrees.
func compare(t *testing.T, scenario func(w *world)) {
	t.Helper()
	t.Parallel()
	start := time.Now()
	var transcripts [2][]string
	for i, binary := range []string{expected, actual} {
		w := newWorld(t, binary, start)
		scenario(w)
		w.stop()
		w.tree("at the end")
		transcripts[i] = w.allow(normalise(w))
		w.wipe()
	}
	if difference := firstDifferences(transcripts[0], transcripts[1]); difference != "" {
		t.Errorf("the programs differ (- expected, + actual):\n%s", difference)
	}
	if path := os.Getenv("AGENT_HUB_TRANSCRIPTS"); path != "" {
		os.WriteFile(filepath.Join(path, t.Name()+".txt"), []byte(strings.Join(transcripts[0], "\n")), 0o600)
	}
}

func newWorld(t *testing.T, binary string, start time.Time) *world {
	base := filepath.Join(scratch, t.Name())
	home := filepath.Join(base, "home")
	w := &world{t: t, base: base, binary: binary, home: home, root: filepath.Join(home, ".dotfiles"), data: filepath.Join(home, ".local/share/agent-hub"), start: start}
	w.wipe()
	w.environment = []string{
		"HOME=" + home,
		"PATH=" + filepath.Join(base, "bin") + ":/usr/bin:/bin:/usr/sbin:/sbin",
		"FAKES=" + filepath.Join(base, "fakes"),
		"TMPDIR=" + filepath.Join(base, "tmp"),
		"TZ=" + cmp.Or(os.Getenv("AGENT_HUB_TZ"), "Asia/Ho_Chi_Minh"),
		"LANG=en_US.UTF-8",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
	}
	for _, folder := range []string{"tmp", "bin", "fakes"} {
		w.must(os.MkdirAll(filepath.Join(base, folder), 0o755))
	}
	w.fakes("codex")
	w.put(".dotfiles/ai/skills/example/SKILL.md", skillText("example", ""))
	for _, folder := range []string{".codex", ".claude", ".config/opencode"} {
		w.mkdir(folder)
	}
	return w
}

func skillText(name, body string) string {
	return "---\nname: " + name + "\ndescription: Example skill\n---\n" + body
}

func (w *world) wipe() {
	filepath.WalkDir(w.base, func(path string, entry os.DirEntry, err error) error {
		if entry != nil && entry.IsDir() {
			os.Chmod(path, 0o755)
		}
		return nil
	})
	w.must(os.RemoveAll(w.base))
}

func (w *world) must(err error) {
	w.t.Helper()
	if err != nil {
		w.t.Fatalf("%s: %v", filepath.Base(w.binary), err)
	}
}

func (w *world) record(format string, arguments ...any) {
	w.transcript = append(w.transcript, strings.Split(fmt.Sprintf(format, arguments...), "\n")...)
}

// path places a relative name in the home folder.
func (w *world) path(name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(w.home, name)
}

func (w *world) ai(name string) string { return filepath.Join(w.root, "ai", name) }

func (w *world) put(name, content string) {
	w.t.Helper()
	path := w.path(name)
	w.must(os.MkdirAll(filepath.Dir(path), 0o755))
	w.must(os.WriteFile(path, []byte(content), 0o644))
	w.must(os.Chtimes(path, fixtureTime, fixtureTime))
}

func (w *world) mkdir(name string) {
	w.t.Helper()
	w.must(os.MkdirAll(w.path(name), 0o755))
}

func (w *world) link(target, name string) {
	w.t.Helper()
	path := w.path(name)
	w.must(os.MkdirAll(filepath.Dir(path), 0o755))
	w.must(os.Symlink(w.path(target), path))
}

func (w *world) remove(name string) {
	w.t.Helper()
	w.must(os.RemoveAll(w.path(name)))
}

func (w *world) chmod(name string, mode os.FileMode) {
	w.t.Helper()
	w.must(os.Chmod(w.path(name), mode))
}

func (w *world) text(name string) string {
	w.t.Helper()
	content, err := os.ReadFile(w.path(name))
	w.must(err)
	return string(content)
}

// run records one command: its output, its errors and its exit code.
func (w *world) run(arguments ...string) string {
	w.t.Helper()
	command := exec.Command(w.binary, arguments...)
	command.Env = w.environment
	command.Dir = w.base
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		w.t.Fatal(err)
	}
	w.record("$ agent-hub %s\nexit %d\nstdout: %s\nstderr: %s", strings.Join(arguments, " "), command.ProcessState.ExitCode(), stdout.String(), stderr.String())
	return stdout.String()
}
