package main

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// driver plays the terminal: it sends keys, and runs the commands the screen answers with.
type driver struct {
	t       *testing.T
	screen  *screen
	preview string
	asked   int
	calls   [][]string
	quit    bool
}

func newDriver(t *testing.T, preview string) *driver {
	d := &driver{t: t, preview: preview}
	d.screen = newScreen(options{platform: "mac"}, d.start, nil)
	d.screen.tasks = d.screen.tasks[:3]
	d.screen.chosen = map[string]bool{"core": true, "fish": true}
	d.send(tea.WindowSizeMsg{Width: 110, Height: 20})
	return d
}

func (d *driver) start(args []string) *job {
	d.calls = append(d.calls, args)
	output, code := []string{d.preview}, 0
	if slices.Contains(args, "--yes") {
		output, code = []string{"  [1/2] core", "  [OK] core complete", "  [2/2] fish", "  [FAIL] fish failed (exit 3)."}, 3
	}
	lines, exit := make(chan string, len(output)), make(chan int, 1)
	for _, line := range output {
		lines <- line
	}
	close(lines)
	exit <- code
	return &job{lines, exit, func() {}}
}

func (d *driver) send(msg tea.Msg) {
	_, command := d.screen.Update(msg)
	d.follow(command)
}

func (d *driver) follow(command tea.Cmd) {
	if command == nil {
		return
	}
	switch msg := command().(type) {
	case tea.QuitMsg:
		d.quit = true
	case tea.BatchMsg:
		for _, next := range msg {
			d.follow(next)
		}
	case tickMsg:
	default:
		d.send(msg)
	}
}

func (d *driver) press(keys ...rune) {
	for _, key := range keys {
		press := tea.Key{Code: key}
		if key >= ' ' && key < 127 {
			press.Text = string(key)
		}
		d.send(tea.KeyPressMsg(press))
	}
}

func (d *driver) shows(wants ...string) {
	d.t.Helper()
	frame := ansi.Strip(d.screen.View().Content)
	expectOutput(d.t, frame, wants...)
	for line := range strings.Lines(frame) {
		if width := ansi.StringWidth(strings.TrimRight(line, "\n")); width > 110 {
			d.t.Errorf("a line is %d columns wide: %s", width, line)
		}
	}
}

func (d *driver) called(i int, args string) {
	d.t.Helper()
	if len(d.calls) <= i || strings.Join(d.calls[i], " ") != "--platform mac --tasks core,fish "+args {
		d.t.Errorf("jobs %v, expected number %d to end with %s", d.calls, i, args)
	}
}

func TestScreenSelectsReviewsAndReportsTheFailedTask(t *testing.T) {
	d := newDriver(t, "  [INFO] Preview complete. Conflicts: 0. No changes made.")
	d.shows("[x] core", "[ ] git", "Tasks 2/3")
	d.press('l', tea.KeyEnter)
	d.shows("Conflicts: 0", "enter apply (links only)")
	d.called(0, "--dry-run --links-only")

	d.press(tea.KeyEnter)
	d.shows("✔ core", "✖ fish", "Failed (exit 3)")
	d.called(1, "--yes --links-only")

	d.press('q')
	if !d.quit || d.screen.result != 3 {
		t.Errorf("quit %v with %d, expected the job's exit code 3", d.quit, d.screen.result)
	}
}

func TestScreenKeepsApplyLockedUntilConflictsAndAccessAreSettled(t *testing.T) {
	d := newDriver(t, "  [INFO] Preview complete. Conflicts: 2. No changes made.")
	d.screen.authorize = func() tea.Cmd {
		d.asked++
		return func() tea.Msg { return sudoMsg{granted: false} }
	}
	d.press(tea.KeyEnter)
	d.shows("2 existing config(s) in the way")
	d.press(tea.KeyEnter)
	d.shows("2 existing config(s) in the way")
	if len(d.calls) != 1 {
		t.Errorf("%d jobs, expected only the preview", len(d.calls))
	}

	d.press('b')
	d.shows("backup on")
	d.called(1, "--dry-run --backup")

	d.press(tea.KeyEnter)
	d.shows("Administrator access was not granted")
	if d.asked != 1 || len(d.calls) != 2 {
		t.Errorf("asked %d times and started %d jobs, expected 1 and 2", d.asked, len(d.calls))
	}
	d.press('q')
	if !d.quit || d.screen.result != 0 {
		t.Errorf("quit %v with %d, expected 0", d.quit, d.screen.result)
	}
}

func TestScreenScrollsAndKeepsItsPlace(t *testing.T) {
	d := newDriver(t, "")
	d.press(tea.KeyEnter)
	for range 30 {
		d.screen.read("line")
	}
	d.screen.log[0] = "the first line"
	d.press(tea.KeyPgUp, tea.KeyPgUp, tea.KeyPgUp)
	d.shows("the first line")
	d.screen.read("one more")
	d.shows("the first line")
	d.press(tea.KeyPgDown, tea.KeyPgDown, tea.KeyPgDown)
	d.shows("one more")
}

func TestJobOutputSplitsAtCarriageReturns(t *testing.T) {
	text := []byte("a\r\nb\rc\nd")
	var lines []string
	for len(text) > 0 {
		advance, line, _ := splitLines(text, true)
		lines = append(lines, string(line))
		text = text[advance:]
	}
	if got := strings.Join(lines, "|"); got != "a|b|c|d" {
		t.Errorf("got %s", got)
	}
}
