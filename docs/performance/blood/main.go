// Times each command this repo moved to Blood or Go against the one it replaced, on the
// same input, and writes the raw samples and a README chart. Suite "tools" is
// ../blood-2026-12-24.md, "scripts" ../scripts-2026-12-24.md, "bar" ../bar-2026-12-24.md
// and "setup" ../setup-2026-12-24.md.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

type command struct {
	Name string   `json:"name"`
	Args []string `json:"args"`
}

type benchCase struct {
	Label  string    `json:"label"`
	Kept   bool      `json:"keptOldTool"`
	Before command   `json:"before"`
	After  command   `json:"after"`
	Sorted bool      `json:"-"` // walk order is not part of the contract
	Live   bool      `json:"-"` // the value moves between runs, so outputs cannot be compared
	Stdin  string    `json:"-"`
	Old    []float64 `json:"beforeMs"`
	New    []float64 `json:"afterMs"`
}

type report struct {
	Title   string            `json:"title,omitempty"`
	Date    string            `json:"date"`
	Machine string            `json:"machine"`
	Ref     string            `json:"beforeCommit"`
	Rounds  int               `json:"rounds"`
	Tools   map[string]string `json:"tools"`
	Cases   []*benchCase      `json:"cases"`
}

func main() {
	suite := flag.String("suite", "tools", "tools, scripts, bar or setup")
	ref := flag.String("ref", "HEAD", "commit that holds the code before the change")
	rust := flag.String("before-dotbin", "", "dotbin built from -ref")
	blood := flag.String("dotbin", os.ExpandEnv("$HOME/.local/bin/dotbin"), "Blood dotbin")
	helpers := flag.String("helpers", os.ExpandEnv("$HOME/.config/sketchybar/helper"), "built SketchyBar helpers")
	tree := flag.String("tree", ".", "folder the search tools walk")
	rounds := flag.Int("rounds", 100, "timed rounds per case")
	out := flag.String("out", "docs/performance/blood-2026-12-24.json", "raw results")
	chart := flag.String("chart", "docs/images/blood-benchmark.svg", "chart")
	redraw := flag.Bool("redraw", false, "only draw the chart again, from the results in -out")
	flag.Parse()
	root := text("git", "rev-parse", "--show-toplevel")
	if *redraw {
		var saved report
		check(json.Unmarshal([]byte(read(filepath.Join(root, *out))), &saved))
		write(filepath.Join(root, *chart), draw(saved), 0o644)
		return
	}
	if (*suite == "tools" || *suite == "bar") && *rust == "" {
		log.Fatal("pass -before-dotbin")
	}

	work, err := os.MkdirTemp("", "blood-bench")
	check(err)
	defer os.RemoveAll(work)
	// The installer builds itself, and HOME is about to change.
	check(os.Setenv("GOCACHE", text("go", "env", "GOCACHE")))
	check(os.Setenv("GOMODCACHE", text("go", "env", "GOMODCACHE")))
	text("git", "-C", root, "archive", "-o", filepath.Join(work, "all.tar"), *ref)
	fixture(work, root, *ref)
	walk, err := filepath.Abs(*tree)
	check(err)

	result := report{
		Date:    time.Now().Format(time.DateOnly),
		Machine: text("sysctl", "-n", "machdep.cpu.brand_string") + ", macOS " + text("sw_vers", "-productVersion"),
		Ref:     text("git", "rev-parse", "--short", *ref),
		Rounds:  *rounds,
	}
	switch *suite {
	case "scripts":
		result.Title = "Run time, shell scripts before and after"
		result.Tools = versions("bjq")
		result.Cases = scriptCases(work, *blood)
	case "bar":
		result.Title = "Run time, SketchyBar plugins before and after"
		result.Tools = versions("bjq", "python3")
		result.Cases = barCases(work, *blood, *rust, *helpers)
	case "setup":
		result.Title = "Run time, setup and scripts before and after"
		result.Tools = versions("git")
		result.Cases = setupCases(work, root, *blood)
	default:
		result.Tools = versions("jq", "bjq", "rg", "bgrep", "fd", "bfd", "bdu", "bawk")
		result.Cases = cases(work, *rust, *blood)
	}
	for _, c := range result.Cases {
		measure(c, walk, *rounds)
		fmt.Printf("%-34s %8.2f → %8.2f ms\n", c.Label, median(c.Old), median(c.New))
		c.Before.Name = filepath.Base(c.Before.Name)
		c.After.Name = filepath.Base(c.After.Name)
	}
	data, err := json.MarshalIndent(result, "", " ")
	check(err)
	write(filepath.Join(root, *out), string(compact(data)), 0o644)
	write(filepath.Join(root, *chart), draw(result), 0o644)
}

func cases(work, rust, blood string) []*benchCase {
	tabs := read(filepath.Join(work, "tabs.json"))
	search := []string{"--color=never", "--no-heading", "--with-filename", "--line-number", "--column", "function"}
	files := []string{"--files", "--hidden"}
	extension := []string{"--type", "f", "--extension", "lua"}
	filter := []string{"-r", ".result.tabs[]? | select(.focused == true) | .tab_id"}
	program := []string{`BEGIN { FS = ":" } { n += length($0) } END { print n }`}
	return []*benchCase{
		{Label: "Folder size: du → bdu", Before: command{"du", []string{"-sh", "."}}, After: command{"bdu", []string{"-sh", "."}}},
		{Label: "tmux memory: shell → dotbin", Live: true, Before: command{filepath.Join(work, "old/terminals/tmux/scripts/ram.sh"), nil}, After: command{blood, []string{"ram"}}},
		{Label: "One JSON filter: jq → bjq", Stdin: tabs, Before: command{"jq", filter}, After: command{"bjq", filter}},
		{Label: "Find by extension: fd → bfd", Sorted: true, Before: command{"fd", extension}, After: command{"bfd", extension}},
		{Label: "fzf file list: rg → bgrep", Sorted: true, Before: command{"rg", files}, After: command{"bgrep", files}},
		{Label: "tmux load: dotbin Rust → Blood", Before: command{rust, []string{"sysstat"}}, After: command{blood, []string{"sysstat"}}},
		{Label: "tmux agents: dotbin Rust → Blood", Before: command{rust, []string{"agents", "--list"}}, After: command{blood, []string{"agents", "--list"}}},
		{Label: "Text search: rg → bgrep", Kept: true, Sorted: true, Before: command{"rg", search}, After: command{"bgrep", search}},
		{Label: "Sum line lengths: awk → bawk", Kept: true, Stdin: tabs, Before: command{"awk", program}, After: command{"bawk", program}},
	}
}

// fixture unpacks the old scripts and fakes the two programs whose answers would change mid-run.
func fixture(work, root, ref string) {
	old := filepath.Join(work, "old")
	check(os.MkdirAll(old, 0o755))
	archive := filepath.Join(work, "old.tar")
	text("git", "-C", root, "archive", "-o", archive, ref, "terminals", "desktop/sketchybar")
	text("tar", "-xf", archive, "-C", old)

	tabs := `{"result":{"tabs":[`
	for i := range 12 {
		tabs += fmt.Sprintf(`{"tab_id":"w1:%d","workspace_id":"w1","number":%d,"label":"tab %d","focused":%t},`, i, i, i, i == 5)
	}
	write(filepath.Join(work, "tabs.json"), strings.TrimSuffix(tabs, ",")+"]}}\n", 0o644)

	bin := filepath.Join(work, "bin")
	write(filepath.Join(bin, "herdr"), "#!/bin/sh\ncat "+work+"/tabs.json\n", 0o755)
	write(filepath.Join(bin, "tmux"), "#!/bin/sh\n[ \"$1\" = list-panes ] && echo '%1|claude|api|0'\nexit 0\n", 0o755)
	home := filepath.Join(work, "home")
	write(filepath.Join(home, ".cache/sketchybar/cat"), "12 45\n", 0o644)
	write(filepath.Join(home, ".cache/sketchybar/disk"), "324 / 494 GB · 170 GB free\n", 0o644)
	later := time.Now().Add(24 * time.Hour)
	check(os.Chtimes(filepath.Join(home, ".cache/sketchybar/cat"), later, later))

	check(os.Setenv("PATH", bin+":"+os.Getenv("PATH")))
	check(os.Setenv("HOME", home))
	check(os.Setenv("TMPDIR", work))
}

// measure alternates which side runs first, so drift in machine load hits both alike.
func measure(c *benchCase, dir string, rounds int) {
	for range 3 {
		_, before := run(c.Before, dir, c.Stdin)
		_, after := run(c.After, dir, c.Stdin)
		if !c.Live && normal(before, c.Sorted) != normal(after, c.Sorted) {
			log.Fatalf("%s: outputs differ", c.Label)
		}
	}
	for i := range rounds {
		if i%2 == 0 {
			c.Old = append(c.Old, timed(c.Before, dir, c.Stdin))
			c.New = append(c.New, timed(c.After, dir, c.Stdin))
		} else {
			c.New = append(c.New, timed(c.After, dir, c.Stdin))
			c.Old = append(c.Old, timed(c.Before, dir, c.Stdin))
		}
	}
}

func timed(c command, dir, stdin string) float64 {
	took, _ := run(c, dir, stdin)
	return float64(took.Microseconds()) / 1000
}

func run(c command, dir, stdin string) (time.Duration, []byte) {
	cmd := exec.Command(c.Name, c.Args...)
	cmd.Dir = dir
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	start := time.Now()
	out, err := cmd.Output()
	took := time.Since(start)
	if err != nil {
		log.Fatalf("%s %v: %v", c.Name, c.Args, err)
	}
	return took, out
}

func normal(out []byte, sorted bool) string {
	if !sorted {
		return string(out)
	}
	lines := strings.Split(string(out), "\n")
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

func versions(tools ...string) map[string]string {
	found := map[string]string{"go": runtime.Version()}
	for _, tool := range tools {
		found[tool] = strings.SplitN(text(tool, "--version"), "\n", 2)[0]
	}
	return found
}

// compact keeps one sample array per line: a number per line would bury the results in the diff.
func compact(data []byte) []byte {
	var out bytes.Buffer
	depth := 0
	for _, line := range strings.SplitAfter(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasSuffix(trimmed, "Ms\": ["):
			depth = 1
			out.WriteString(strings.TrimRight(line, "\n"))
		case depth == 1 && strings.HasPrefix(trimmed, "]"):
			depth = 0
			out.WriteString(trimmed + "\n")
		case depth == 1:
			out.WriteString(trimmed)
		default:
			out.WriteString(line)
		}
	}
	return append(out.Bytes(), '\n')
}

func median(samples []float64) float64 {
	sorted := slices.Sorted(slices.Values(samples))
	return (sorted[(len(sorted)-1)/2] + sorted[len(sorted)/2]) / 2
}

func text(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		log.Fatalf("%s %v: %v", name, args, err)
	}
	return strings.TrimSpace(string(out))
}

func read(path string) string {
	data, err := os.ReadFile(path)
	check(err)
	return string(data)
}

func write(path, content string, mode os.FileMode) {
	check(os.MkdirAll(filepath.Dir(path), 0o755))
	check(os.WriteFile(path, []byte(content), mode))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
