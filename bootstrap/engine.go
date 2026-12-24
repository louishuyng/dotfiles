package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// setup runs tasks. Its first failure stays in err and turns every later step into a no-op, so a
// task reads as a plain list of steps.
type setup struct {
	platform  string
	repo      string
	home      string
	config    string
	cache     string
	backupDir string
	linksOnly bool
	backup    bool
	dryRun    bool

	current      string
	conflicts    int
	managerReady bool
	dotbinBuilt  bool
	err          error
	out          io.Writer
	child        atomic.Pointer[os.Process]
}

func newSetup(repo string, opts options) (*setup, error) {
	home := os.Getenv("HOME")
	stamp := fmt.Sprintf("%s-%d", time.Now().Format("20060102-150405"), os.Getpid())
	s := &setup{
		platform:  opts.platform,
		repo:      repo,
		home:      home,
		config:    envOr("XDG_CONFIG_HOME", home+"/.config"),
		cache:     envOr("XDG_CACHE_HOME", home+"/.cache") + "/dotfiles-bootstrap",
		backupDir: envOr("XDG_STATE_HOME", home+"/.local/state") + "/dotfiles-bootstrap/backups/" + stamp,
		linksOnly: opts.linksOnly,
		backup:    opts.backup,
		current:   "preflight",
		out:       os.Stdout,
	}
	for _, folder := range []string{home, s.config, s.cache, s.backupDir} {
		if !filepath.IsAbs(folder) {
			return nil, fmt.Errorf("Home and XDG directories must be absolute: %s", folder)
		}
	}
	addToPath(home+"/.local/bin", home+"/.local/share/mise/shims")
	// Setup installs what is missing; upgrading an app that is already running is the user's call (brew upgrade).
	return s, os.Setenv("HOMEBREW_NO_INSTALL_UPGRADE", "1")
}

func (s *setup) heading(text string) { fmt.Fprintf(s.out, "\n  %s\n\n", text) }

func (s *setup) info(format string, args ...any) {
	if s.err == nil {
		fmt.Fprintf(s.out, "  [INFO] "+format+"\n", args...)
	}
}

func (s *setup) success(format string, args ...any) {
	fmt.Fprintf(s.out, "  [OK] "+format+"\n", args...)
}

func (s *setup) fail(format string, args ...any) {
	if s.err == nil {
		s.err = fmt.Errorf(format, args...)
	}
}

// commandError is a command that could not start or did not succeed.
type commandError struct {
	code  int
	cause error
}

func (e *commandError) Error() string { return e.cause.Error() }

func commandFailure(err error) error {
	if err == nil {
		return nil
	}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return &commandError{exitOf(exit.ProcessState), err}
	}
	return &commandError{127, err}
}

func exitOf(state *os.ProcessState) int {
	if code := state.ExitCode(); code >= 0 {
		return code
	}
	return 130 // ended by a signal
}

// failure explains a failed command and how to retry its task. A refusal explains itself.
func (s *setup) failure() error {
	failed, ok := errors.AsType[*commandError](s.err)
	if !ok {
		return s.err
	}
	fmt.Fprintf(os.Stderr, "  %v\n", failed)
	fmt.Fprintf(os.Stderr, "\n  [FAIL] %s failed (exit %d). Completed tasks remain applied.\n", s.current, failed.code)
	retry := []string{"bash", s.repo + "/bootstrap/bootstrap.sh", "--tasks", s.current}
	if s.backup {
		retry = append(retry, "--backup")
	}
	if s.linksOnly {
		retry = append(retry, "--links-only")
	}
	fmt.Fprintf(os.Stderr, "  Fix the error above, then retry: %s\n", quoteAll(retry))
	return exitCode(failed.code)
}

func (s *setup) stopOnSignal() func() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		if _, open := <-signals; !open {
			return
		}
		if child := s.child.Load(); child != nil {
			_ = child.Signal(os.Interrupt)
		}
		fmt.Fprint(os.Stderr, "\n  [CANCELLED] Setup stopped; completed tasks remain applied.\n")
		os.Exit(130)
	}()
	return func() {
		signal.Stop(signals)
		close(signals)
	}
}

// run prints a command, and runs it unless this is a preview.
func (s *setup) run(args ...string) { s.runIn("", args...) }

func (s *setup) runIn(folder string, args ...string) {
	if s.err != nil {
		return
	}
	line := quoteAll(args)
	if folder != "" {
		line = "cd " + quote(folder) + " && " + line
	}
	fmt.Fprintf(s.out, "    $ %s\n", line)
	if !s.dryRun {
		s.err = s.start(folder, s.out, args)
	}
}

func (s *setup) start(folder string, out io.Writer, args []string) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = folder
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, os.Stderr
	if err := cmd.Start(); err != nil {
		return commandFailure(err)
	}
	s.child.Store(cmd.Process)
	defer s.child.Store(nil)
	return commandFailure(cmd.Wait())
}

// saveOutput replaces a file with a command's output, and keeps the old one when the command fails.
func (s *setup) saveOutput(file string, args ...string) {
	s.run("mkdir", "-p", filepath.Dir(file))
	if s.err != nil {
		return
	}
	fmt.Fprintf(s.out, "    $ %s > %s\n", quoteAll(args), quote(file))
	if s.dryRun {
		return
	}
	var text strings.Builder
	if s.err = s.start("", &text, args); s.err != nil {
		return
	}
	temporary := file + ".tmp"
	if s.err = os.WriteFile(temporary, []byte(text.String()), 0o600); s.err == nil {
		s.err = os.Rename(temporary, file)
	}
}

// link points target at source. What is there already moves to the backup folder, if the user allowed it.
func (s *setup) link(source, target string) {
	if s.err != nil {
		return
	}
	ours := source == s.repo || strings.HasPrefix(source, s.repo+"/")
	if !exists(source) && (!s.dryRun || ours) {
		s.fail("Missing config source: %s", source)
		return
	}
	if sameFile(source, target) {
		s.info("Already linked: %s", target)
		return
	}
	if strings.HasPrefix(source, target+"/") {
		s.fail("Refusing to replace a directory containing the source checkout: %s", target)
		return
	}
	saved := s.moveAside(target)
	s.run("mkdir", "-p", filepath.Dir(target))
	if s.err != nil {
		return
	}
	if s.run("ln", "-s", source, target); s.err != nil {
		if saved != "" {
			_ = os.Rename(saved, target)
		}
		s.err = fmt.Errorf("Could not link %s; its previous config was restored.", target)
	}
}

func (s *setup) moveAside(target string) string {
	if _, err := os.Lstat(target); err != nil {
		return ""
	}
	s.conflicts++
	saved := filepath.Join(s.backupDir, strings.TrimPrefix(target, s.home+"/"))
	if s.dryRun {
		s.info("Conflict: %s (requires --backup)", target)
	} else if !s.backup {
		s.fail("Config exists: %s. Review with --dry-run; use --backup to preserve it.", target)
	}
	if !s.backup {
		return ""
	}
	s.run("mkdir", "-p", filepath.Dir(saved))
	s.run("mv", target, saved)
	return saved
}

// linkConfig links a path in the repository to a name in the config folder.
func (s *setup) linkConfig(source, name string) { s.link(s.inRepo(source), s.config+"/"+name) }

// linkHome links a path in the repository to a path in the home folder.
func (s *setup) linkHome(source, target string) { s.link(s.inRepo(source), s.inHome(target)) }

func (s *setup) inRepo(path string) string { return s.repo + "/" + path }

func (s *setup) inHome(path string) string { return s.home + "/" + path }

func (s *setup) clone(url, target string) {
	if s.err != nil {
		return
	}
	if exists(target + "/.git") {
		s.info("Checkout exists: %s", target)
		return
	}
	if _, err := os.Lstat(target); err == nil {
		s.fail("Checkout path exists but is not a Git repo: %s", target)
		return
	}
	s.run("mkdir", "-p", filepath.Dir(target))
	s.run("git", "clone", "--depth=1", url, target)
}
