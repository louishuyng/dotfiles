package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type step int

const (
	selecting step = iota
	reviewing
	applying
)

type status int

const (
	pending status = iota
	running
	done
	failed
)

const logLimit = 5000

var (
	conflictCount = regexp.MustCompile(`Conflicts: (\d+)`)
	taskBegun     = regexp.MustCompile(`^\s+\[\d+/\d+\] (\S+)`)
	taskEnded     = regexp.MustCompile(`^\s+\[OK\] (\S+) complete`)
)

// screen chooses tasks and shows output. Every change to the machine is made by the job it starts.
type screen struct {
	platform string
	tasks    []task
	start    func(args []string) *job
	// authorize gets administrator access before packages install. Nil skips it.
	authorize func() tea.Cmd

	step      step
	width     int
	height    int
	cursor    int
	top       int
	chosen    map[string]bool
	linksOnly bool
	backup    bool

	job        *job
	log        []string
	scrollBack int
	conflicts  int
	state      map[string]status
	current    string
	frame      int
	note       string
	exit       int
	result     int
}

type (
	lineMsg    string
	doneMsg    int
	tickMsg    struct{}
	sudoMsg    struct{ granted bool }
	refreshMsg struct{}
)

func newScreen(opts options, start func([]string) *job, authorize func() tea.Cmd) *screen {
	s := &screen{
		platform:  opts.platform,
		tasks:     tasksFor(opts.platform),
		start:     start,
		authorize: authorize,
		width:     80,
		height:    24,
		chosen:    map[string]bool{},
		linksOnly: opts.linksOnly,
		backup:    opts.backup,
	}
	for _, task := range s.tasks[:5] { // the everyday core set
		s.chosen[task.id] = true
	}
	return s
}

func openScreen(opts options) error {
	s := newScreen(opts, startJob, askForSudo)
	if _, err := tea.NewProgram(s).Run(); err != nil {
		return err
	}
	if s.result != 0 {
		return exitCode(s.result)
	}
	return nil
}

// askForSudo leaves the screen for the password prompt: a job's output is piped, so sudo could not ask later.
func askForSudo() tea.Cmd {
	command := exec.Command("sudo", "-v", "-p", "\n  Package installs may need administrator access.\n  Password: ")
	return tea.ExecProcess(command, func(err error) tea.Msg { return sudoMsg{err == nil} })
}

func (s *screen) Init() tea.Cmd { return nil }

func (s *screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		return s, s.press(msg.String())
	case lineMsg:
		s.read(string(msg))
		return s, s.job.next
	case doneMsg:
		s.finish(int(msg))
	case tickMsg:
		if s.step == applying && s.job != nil {
			s.frame++
			return s, tick()
		}
	case sudoMsg:
		if !msg.granted {
			s.note = " Administrator access was not granted. Nothing changed."
			return s, nil
		}
		return s, tea.Batch(s.apply(), refreshSudo())
	case refreshMsg:
		if s.job != nil {
			_ = exec.Command("sudo", "-n", "-v").Run()
			return s, refreshSudo()
		}
	}
	return s, nil
}

func tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
}

// refreshSudo keeps the administrator access of a long install from expiring.
func refreshSudo() tea.Cmd {
	return tea.Tick(time.Minute, func(time.Time) tea.Msg { return refreshMsg{} })
}

func (s *screen) press(key string) tea.Cmd {
	if key == "ctrl+c" {
		if s.job != nil {
			s.job.stop()
		}
		return s.quit(130)
	}
	s.note = ""
	if key == "q" && s.job == nil {
		if s.step == applying {
			return s.quit(s.exit)
		}
		return s.quit(0)
	}
	if s.step == selecting {
		return s.pressSelecting(key)
	}
	page := s.rows() - 1
	switch key {
	case "up", "k":
		s.scroll(1)
	case "down", "j":
		s.scroll(-1)
	case "pgup":
		s.scroll(page)
	case "pgdown":
		s.scroll(-page)
	default:
		if s.step == reviewing && s.job == nil {
			return s.pressReviewing(key)
		}
	}
	return nil
}

func (s *screen) pressSelecting(key string) tea.Cmd {
	switch key {
	case "up", "k":
		s.cursor = max(0, s.cursor-1)
	case "down", "j":
		s.cursor = min(len(s.tasks)-1, s.cursor+1)
	case "space":
		id := s.tasks[s.cursor].id
		s.chosen[id] = !s.chosen[id]
	case "a":
		all := len(s.selected()) < len(s.tasks)
		for _, task := range s.tasks {
			s.chosen[task.id] = all
		}
	case "l":
		s.linksOnly = !s.linksOnly
	case "b":
		s.backup = !s.backup
	case "esc":
		return s.quit(0)
	case "enter":
		if len(s.selected()) > 0 {
			return s.review()
		}
		s.note = " Select at least one task with space."
	}
	return nil
}

func (s *screen) pressReviewing(key string) tea.Cmd {
	switch key {
	case "esc":
		s.step = selecting
	case "b":
		s.backup = !s.backup
		return s.review()
	case "enter":
		if s.exit != 0 || s.conflicts > 0 && !s.backup {
			return nil
		}
		if !s.linksOnly && s.authorize != nil {
			return s.authorize()
		}
		return s.apply()
	}
	return nil
}

func (s *screen) quit(result int) tea.Cmd {
	s.result = result
	return tea.Quit
}

func (s *screen) selected() []string {
	var ids []string
	for _, task := range s.tasks {
		if s.chosen[task.id] {
			ids = append(ids, task.id)
		}
	}
	return ids
}

func (s *screen) review() tea.Cmd {
	s.step = reviewing
	s.conflicts = 0
	return s.run("--dry-run")
}

func (s *screen) apply() tea.Cmd {
	s.step = applying
	s.state = map[string]status{}
	s.current = ""
	return tea.Batch(s.run("--yes"), tick())
}

func (s *screen) run(mode string) tea.Cmd {
	args := []string{"--platform", s.platform, "--tasks", strings.Join(s.selected(), ","), mode}
	if s.linksOnly {
		args = append(args, "--links-only")
	}
	if s.backup {
		args = append(args, "--backup")
	}
	s.log, s.scrollBack, s.exit = nil, 0, 0
	s.job = s.start(args)
	return s.job.next
}

func (s *screen) read(line string) {
	s.log = append(s.log, line)
	if len(s.log) > logLimit {
		s.log = s.log[1:]
	}
	if s.scrollBack > 0 { // keep the lines in view in place while new ones arrive
		s.scroll(1)
	}
	if found := conflictCount.FindStringSubmatch(line); found != nil {
		s.conflicts, _ = strconv.Atoi(found[1])
	}
	if s.step != applying {
		return
	}
	if found := taskBegun.FindStringSubmatch(line); found != nil {
		s.current = found[1]
		s.state[s.current] = running
	}
	if found := taskEnded.FindStringSubmatch(line); found != nil {
		s.state[found[1]] = done
	}
}

func (s *screen) finish(code int) {
	s.job = nil
	s.exit = code
	if s.step == applying && code != 0 && s.state[s.current] == running {
		s.state[s.current] = failed
	}
}

func (s *screen) rows() int { return max(1, s.height-6) } // header 3, footer 1, pane borders 2

func (s *screen) scroll(lines int) {
	s.scrollBack = max(0, min(s.scrollBack+lines, len(s.log)-s.rows()))
}

func (s *screen) hint() (string, tone) {
	switch {
	case s.note != "":
		return s.note, warn
	case s.step == selecting:
		return " ↑↓ move   space toggle   a all   enter review   q quit", dim
	case s.step == reviewing && s.job != nil:
		return " Previewing…", dim
	case s.step == reviewing && s.exit != 0:
		return " Preview failed.   esc back   q quit", bad
	case s.step == reviewing && s.conflicts > 0 && !s.backup:
		return fmt.Sprintf(" %d existing config(s) in the way.   b back them up   esc back   q quit", s.conflicts), warn
	case s.step == reviewing:
		apply, backup := "enter apply", "off"
		if s.linksOnly {
			apply += " (links only)"
		}
		if s.backup {
			backup = "on"
		}
		return fmt.Sprintf(" ↑↓ scroll   %s   b backup %s   esc back   q quit", apply, backup), dim
	case s.job != nil:
		return " ↑↓ scroll   ctrl+c stop", dim
	case s.exit == 0:
		return " Setup complete.   q quit", accent
	}
	return fmt.Sprintf(" Failed (exit %d); completed tasks remain applied. The retry command is in the log.   q quit", s.exit), bad
}
