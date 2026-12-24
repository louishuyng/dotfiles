package agenthub

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	uuidText   = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}`)
	timeText   = regexp.MustCompile(`20\d\d-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z`)
	millisText = regexp.MustCompile(`\b1[6-9]\d{11}\b`)
	// unstable holds the usage cache, whose format is free.
	folderTime = regexp.MustCompile(`20\d\d-\d\d-\d\dT\d\d-\d\d-\d\d-\d{3}Z`)
	unstable   = regexp.MustCompile(`/cache/usage\.sqlite`)
)

// normalise hides only the values a program makes up: tokens, new IDs and the current time.
func normalise(w *world) []string {
	text := strings.Join(w.transcript, "\n")
	for _, secret := range w.secrets {
		text = strings.ReplaceAll(text, secret, "<token>")
	}
	text = uuidText.ReplaceAllString(text, "<uuid>")
	text = folderTime.ReplaceAllString(text, "<folder time>")
	text = timeText.ReplaceAllStringFunc(text, func(found string) string {
		at, err := time.Parse("2006-01-02T15:04:05.000Z", found)
		if err == nil && w.isNow(at) {
			return "<now>"
		}
		return found
	})
	text = millisText.ReplaceAllStringFunc(text, func(found string) string {
		at, err := strconv.ParseInt(found, 10, 64)
		if err == nil && w.isNow(time.UnixMilli(at)) {
			return "<ms>"
		}
		return found
	})
	return strings.Split(text, "\n")
}

func (w *world) isNow(at time.Time) bool {
	return at.After(w.start.Add(-time.Second)) && at.Before(time.Now().Add(time.Second))
}

// tree records every file: its kind, mode, link target and content.
func (w *world) tree(label string) {
	w.t.Helper()
	var entries []string
	w.must(filepath.WalkDir(w.base, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, _ := filepath.Rel(w.base, path)
		if name == "bin" || name == "." || name == "upstream" || unstable.MatchString(path) {
			if name == "bin" || name == "upstream" {
				return fs.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		line := fmt.Sprintf("%s %v", uuidText.ReplaceAllString(name, "<uuid>"), info.Mode())
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			line += " -> " + target
		case info.Mode().IsRegular():
			content, err := os.ReadFile(path)
			if err != nil {
				line += " unreadable"
				break
			}
			if len(content) > 1<<20 {
				line += fmt.Sprintf(" %d bytes", len(content))
				break
			}
			line += "\n" + indent(w.steady(name, string(content)))
		}
		entries = append(entries, line)
		return nil
	}))
	slices.Sort(entries)
	w.record("== files %s", label)
	w.record("%s", strings.Join(entries, "\n"))
}

// steady sorts the parallel part of the Codex request log, whose order is not defined.
func (w *world) steady(name, content string) string {
	if name != "fakes/codex.log" {
		return content
	}
	lines := strings.Split(content, "\n")
	for from := 0; from < len(lines); from++ {
		to := from
		for to < len(lines) && strings.HasPrefix(lines[to], "plugin/read ") {
			to++
		}
		slices.Sort(lines[from:to])
		from = max(from, to-1)
	}
	return strings.Join(lines, "\n")
}

func indent(text string) string { return "    " + strings.ReplaceAll(text, "\n", "\n    ") }

func firstDifferences(want, got []string) string {
	var out strings.Builder
	shown := 0
	for at := range max(len(want), len(got)) {
		left, right := line(want, at), line(got, at)
		if left == right {
			continue
		}
		if shown == 0 {
			for before := max(0, at-12); before < at; before++ {
				fmt.Fprintf(&out, "  %s\n", clip(want[before], 0))
			}
		}
		from := commonPrefix(left, right)
		fmt.Fprintf(&out, "- %s\n+ %s\n", clip(left, from), clip(right, from))
		if shown++; shown == 8 {
			break
		}
	}
	return out.String()
}

func line(lines []string, at int) string {
	if at < len(lines) {
		return lines[at]
	}
	return "<end>"
}

func commonPrefix(a, b string) int {
	at := 0
	for at < min(len(a), len(b)) && a[at] == b[at] {
		at++
	}
	return at
}

func clip(text string, from int) string {
	start := max(0, from-60)
	end := min(len(text), start+300)
	return cmp.Or(map[bool]string{true: "…"}[start > 0], "") + text[start:end]
}
