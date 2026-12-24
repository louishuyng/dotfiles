package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"syscall"
)

// chosenTasks puts the requested tasks in dependency order, each of them once.
func chosenTasks(platform, requested string) ([]task, error) {
	if !taskList.MatchString(requested) {
		return nil, errors.New("--tasks needs comma-separated task IDs without whitespace or empty IDs.")
	}
	ids := strings.Split(requested, ",")
	available := tasksFor(platform)
	for _, id := range ids {
		if !slices.ContainsFunc(available, func(t task) bool { return t.id == id }) {
			return nil, fmt.Errorf("Unknown or unsupported %s task: %s (see --list).", platform, id)
		}
	}
	return slices.DeleteFunc(available, func(t task) bool { return !slices.Contains(ids, t.id) }), nil
}

func setUp(repo string, opts options) error {
	s, err := newSetup(repo, opts)
	if err != nil {
		return err
	}
	if opts.requested == "" {
		if opts.yes {
			return errors.New("--yes requires explicit --tasks.")
		}
		if opts.requested, err = askTasks(opts.platform); err != nil {
			return err
		}
	}
	tasks, err := chosenTasks(opts.platform, opts.requested)
	if err != nil {
		return err
	}
	stop := s.stopOnSignal()
	defer stop()

	if err := s.review(tasks); err != nil {
		return err
	}
	if opts.dryRun {
		s.info("Preview complete. Conflicts: %d. No changes made.", s.conflicts)
		return nil
	}
	if err := checkPlatform(opts.platform); err != nil {
		return err
	}
	if err := s.askToApply(opts.yes); err != nil {
		return err
	}
	return s.apply(tasks)
}

func (s *setup) review(tasks []task) error {
	s.dryRun = true
	s.heading("REVIEW / " + s.platform)
	ids := make([]string, len(tasks))
	for i, task := range tasks {
		ids[i] = task.id
	}
	fmt.Fprintf(s.out, "  Repository: %s\n  Config: %s\n  Tasks: %s\n", s.repo, s.config, strings.Join(ids, " "))
	s.info("Existing configs are preserved. No login-shell, SSH-key, hostname, or Spotlight changes.")
	s.info("Package tasks may request administrator access; downloaded upstream installers/builds are shown below.")
	s.link(s.repo, s.inHome(".dotfiles"))
	for _, task := range tasks {
		if s.err != nil {
			break
		}
		s.current = task.id
		fmt.Fprintf(s.out, "\n  + %s\n", task.id)
		task.apply(s)
	}
	return s.failure()
}

func (s *setup) askToApply(yes bool) error {
	if s.conflicts > 0 && !s.backup {
		if yes || !isTerminal() {
			return errors.New("Conflicting configs found. Review --dry-run, then pass --backup to preserve them.")
		}
		if !confirm(fmt.Sprintf("Back up %d conflicting configs before linking?", s.conflicts)) {
			s.info("Cancelled. No changes made.")
			return exitCode(0)
		}
		s.backup = true
	}
	if yes {
		return nil
	}
	if !isTerminal() {
		return errors.New("No terminal: use --yes after reviewing --dry-run.")
	}
	if !confirm("Apply the selected setup tasks?") {
		s.info("Cancelled. No changes made.")
		return exitCode(0)
	}
	return nil
}

func (s *setup) apply(tasks []task) error {
	s.dryRun = false
	s.managerReady = false
	s.dotbinBuilt = false
	s.current = "preflight"
	syscall.Umask(0o077)
	s.heading("APPLY")
	s.link(s.repo, s.inHome(".dotfiles"))
	for i, task := range tasks {
		if s.err != nil {
			break
		}
		s.current = task.id
		fmt.Fprintf(s.out, "\n  [%d/%d] %s\n", i+1, len(tasks), task.id)
		task.apply(s)
		if s.err == nil {
			s.success("%s complete", task.id)
		}
	}
	if err := s.failure(); err != nil {
		return err
	}
	s.success("Setup complete. Open a new terminal to use the linked configs.")
	if exists(s.backupDir) {
		s.info("Backups: %s", s.backupDir)
	}
	s.info("Manual steps and platform limits: bootstrap/README.md")
	return nil
}
