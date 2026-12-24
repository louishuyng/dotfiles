// Fails when a relative Markdown link in a tracked doc points at a missing file.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	fence    = regexp.MustCompile("^\\s*```")
	link     = regexp.MustCompile(`\]\(([^)]+)\)`)
	external = regexp.MustCompile(`^(https?://|mailto:|/|<)`)
)

// Vendored skills, and plans and specs that record old paths, are not maintained docs.
var unmaintained = []string{
	":!ai/vendor", ":!ai/skills", ":!ai/pi/agent/skills", ":!docs/superpowers", ":!docs/plans",
	":!desktop/sketchybar/README.upstream.md",
}

func main() {
	missing, err := missingLinks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "  [FAIL] %v\n", err)
		os.Exit(1)
	}
	for _, problem := range missing {
		fmt.Fprintf(os.Stderr, "  [FAIL] %s\n", problem)
	}
	if len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "  [FAIL] %d broken links\n", len(missing))
		os.Exit(1)
	}
	fmt.Println("  [OK] Markdown links resolve")
}

func missingLinks() ([]string, error) {
	root, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("find the repository: %w", err)
	}
	if err := os.Chdir(strings.TrimSpace(string(root))); err != nil {
		return nil, err
	}
	files, err := exec.Command("git", append([]string{"ls-files", "-z", "--", "*.md"}, unmaintained...)...).Output()
	if err != nil {
		return nil, fmt.Errorf("list the docs: %w", err)
	}
	var missing []string
	for file := range strings.SplitSeq(strings.TrimRight(string(files), "\x00"), "\x00") {
		text, err := os.ReadFile(file)
		if os.IsNotExist(err) { // deleted, but not staged yet
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, target := range targets(string(text)) {
			if _, err := os.Stat(filepath.Join(filepath.Dir(file), target)); err != nil {
				missing = append(missing, file+" -> "+target)
			}
		}
	}
	return missing, nil
}

// targets returns the relative link targets outside fenced code, without anchors and titles.
func targets(text string) []string {
	var found []string
	fenced := false
	for line := range strings.Lines(text) {
		if fence.MatchString(line) {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		for _, match := range link.FindAllStringSubmatch(line, -1) {
			target, _, _ := strings.Cut(match[1], "#")
			target, _, _ = strings.Cut(target, " ")
			if target != "" && !external.MatchString(target) {
				found = append(found, target)
			}
		}
	}
	return found
}
