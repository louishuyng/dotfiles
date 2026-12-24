package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const branches = 16

// setupCases times the installer and the branch list of -ref against those of the checkout at root.
func setupCases(work, root, dotbin string) []*benchCase {
	old := filepath.Join(work, "old")
	text("tar", "-xf", filepath.Join(work, "all.tar"), "-C", old)
	installer := func(tree string, args ...string) command {
		return command{"bash", append([]string{filepath.Join(tree, "bootstrap/bootstrap.sh"), "--platform", "mac"}, args...)}
	}
	var tasks []string
	for line := range strings.Lines(text("bash", filepath.Join(old, "bootstrap/bootstrap.sh"), "--platform", "mac", "--list")) {
		tasks = append(tasks, strings.Fields(line)[0])
	}
	plan := []string{"--dry-run", "--tasks", strings.Join(tasks, ",")}
	repo := branchFixture(work)
	return []*benchCase{
		{Label: fmt.Sprintf("Branch list, %d branches", branches), Before: inFolder(repo, filepath.Join(old, "scripts/better_branch")), After: inFolder(repo, dotbin, "script", "better_branch")},
		{Label: fmt.Sprintf("Setup plan of all %d tasks", len(tasks)), Live: true, Before: installer(old, plan...), After: installer(root, plan...)},
		{Label: "Setup task list", Before: installer(old, "--list"), After: installer(root, "--list")},
	}
}

func inFolder(folder string, args ...string) command {
	return command{"env", append([]string{"-C", folder}, args...)}
}

func branchFixture(work string) string {
	repo := filepath.Join(work, "branches")
	for _, name := range []string{"AUTHOR", "COMMITTER"} {
		check(os.Setenv("GIT_"+name+"_NAME", "bench"))
		check(os.Setenv("GIT_"+name+"_EMAIL", "bench@localhost"))
		check(os.Setenv("GIT_"+name+"_DATE", "2026-01-01T00:00:00Z")) // "3 seconds ago" would change mid-run
	}
	text("git", "init", "-q", "-b", "main", repo)
	text("git", "-C", repo, "commit", "-q", "--allow-empty", "-m", "first")
	for i := range branches {
		text("git", "-C", repo, "switch", "-q", "-c", fmt.Sprintf("topic/%d", i), "main")
		text("git", "-C", repo, "commit", "-q", "--allow-empty", "-m", "work")
	}
	return repo
}
