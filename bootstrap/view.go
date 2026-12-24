package main

import (
	"fmt"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type tone string

const (
	plain  tone = "#cdd6f4"
	dim    tone = "#6c7086"
	accent tone = "#a6e3a1"
	info   tone = "#89dceb"
	warn   tone = "#f9e2af"
	bad    tone = "#f38ba8"
)

const (
	optionsWidth = 38
	statusWidth  = 26
)

var (
	spinner     = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
	taskLine    = regexp.MustCompile(`^\s+(\+ |\[\d+/\d+\])`)
	commandLine = regexp.MustCompile(`^\s+\$ `)
)

func (t tone) paint(text string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(string(t))).Render(text)
}

func toneOf(line string) tone {
	switch {
	case strings.Contains(line, "[FAIL]"), strings.Contains(line, "[CANCELLED]"):
		return bad
	case strings.Contains(line, "[OK]"):
		return accent
	case strings.Contains(line, "Conflict"):
		return warn
	case taskLine.MatchString(line):
		return info
	case commandLine.MatchString(line):
		return dim
	}
	return plain
}

func (s *screen) View() tea.View {
	left, right := s.selectPanes()
	if s.step != selecting {
		left, right = s.jobPanes()
	}
	hint, tint := s.hint()
	view := tea.NewView(strings.Join([]string{
		pane("", []string{s.header()}, s.width, 1),
		lipgloss.JoinHorizontal(lipgloss.Top, left, right),
		tint.paint(ansi.Truncate(hint, s.width, "…")),
	}, "\n"))
	view.AltScreen = true
	return view
}

func (s *screen) header() string {
	out := plain.paint("DOTFILES / " + s.platform + "    ")
	for i, name := range []string{"1 Select", "2 Review", "3 Apply"} {
		tint := dim
		if step(i) == s.step {
			tint = accent
		}
		if i < 2 {
			name += "  ›  "
		}
		out += tint.paint(name)
	}
	return out
}

func (s *screen) selectPanes() (string, string) {
	height := s.rows()
	s.top = max(min(s.top, s.cursor), s.cursor-height+1)
	var lines []string
	for i, task := range s.tasks[s.top:min(len(s.tasks), s.top+height)] {
		mark, tint := " ", dim
		if s.chosen[task.id] {
			tint = plain
		}
		if s.top+i == s.cursor {
			mark, tint = "❯", accent
		}
		lines = append(lines, tint.paint(fmt.Sprintf("%s %s %-10s %s", mark, check(s.chosen[task.id]), task.id, task.label)))
	}
	option := func(on bool, text string) string {
		if on {
			return accent.paint(check(on) + text)
		}
		return plain.paint(check(on) + text)
	}
	choices := []string{
		option(s.linksOnly, " l  Links only"),
		dim.paint("    Link configs, install nothing"),
		"",
		option(s.backup, " b  Back up conflicts"),
		dim.paint("    Move existing configs to a"),
		dim.paint("    dated backup, then link"),
		"",
		dim.paint("Nothing changes before Apply."),
	}
	title := fmt.Sprintf(" Tasks %d/%d ", len(s.selected()), len(s.tasks))
	return pane(title, lines, s.width-optionsWidth, height), pane(" Options ", choices, optionsWidth, height)
}

func (s *screen) jobPanes() (string, string) {
	height := s.rows()
	var states []string
	for _, id := range s.selected() {
		states = append(states, s.stateOf(id))
	}
	end := len(s.log) - s.scrollBack
	var lines []string
	for _, line := range s.log[max(0, end-height):end] {
		lines = append(lines, toneOf(line).paint(line))
	}
	title := " Log "
	if s.step == reviewing {
		title = " Plan (dry run) "
	}
	return pane(fmt.Sprintf(" Tasks %d ", len(states)), states, statusWidth, height), pane(title, lines, s.width-statusWidth, height)
}

func (s *screen) stateOf(id string) string {
	if s.step == reviewing {
		return plain.paint("• " + id)
	}
	switch s.state[id] {
	case running:
		return info.paint(string(spinner[s.frame%len(spinner)]) + " " + id)
	case done:
		return accent.paint("✔ " + id)
	case failed:
		return bad.paint("✖ " + id)
	}
	return dim.paint("○ " + id)
}

func check(on bool) string {
	if on {
		return "[x]"
	}
	return "[ ]"
}

// pane draws lines in a titled box, cut to its size.
func pane(title string, lines []string, width, height int) string {
	inner := max(0, width-4)
	title = ansi.Truncate(title, inner, "")
	side := dim.paint("│")
	rows := []string{dim.paint("╭─") + accent.paint(title) + dim.paint(strings.Repeat("─", max(0, inner+1-ansi.StringWidth(title)))+"╮")}
	for i := range height {
		text := ""
		if i < len(lines) {
			text = ansi.Truncate(lines[i], inner, "…")
		}
		rows = append(rows, side+" "+text+strings.Repeat(" ", inner-ansi.StringWidth(text))+" "+side)
	}
	return strings.Join(append(rows, dim.paint("╰"+strings.Repeat("─", inner+2)+"╯")), "\n")
}
