package dotbin

import (
	"strings"
	"testing"
)

// newProjects has a tmux session "widgets" rooted at ~/widgets, with one window in ~/widgets/api.
func newProjects(t *testing.T) *machine {
	m := newMachine(t, "TMUX=fake")
	m.write(".config/sesh/sesh.toml", "[[session]]\nname = \"widgets\"\npath = \"~/widgets\"\n")
	m.answers("tmux list-sessions", "widgets\n")
	m.answers("tmux list-windows", "1 "+m.home+"/widgets/api\n")
	return m
}

func TestProjectListShowsWindowsThenFolders(t *testing.T) {
	m := newProjects(t)
	m.answers("tmux list-windows", "widgets:1 api\n")
	m.answers("zoxide", "/code/group/web\n")
	rows := strings.Split(m.dotbin("projects", "--list"), "\n")
	equal(t, len(rows), 3)
	contains(t, rows[0], "widgets:1 api\twidgets:1")
	contains(t, rows[1], "group/web\t/code/group/web")

	m.failing = "tmux list-windows"
	out, status := m.run(dotbin, "projects", "--list")
	equal(t, status, 2)
	lacks(t, out, "/code/group/web")
}

func TestOpeningAProjectReusesItsWindow(t *testing.T) {
	m := newProjects(t)
	m.dotbin("projects", "--route", "widgets:1")
	m.dotbin("projects", "--route", m.home+"/widgets/api")
	equal(t, strings.Count(m.calls(), "tmux switch-client -t widgets:1\n"), 2)
	lacks(t, m.calls(), "new-")

	m.dotbin("projects", "--route", m.home+"/widgets/web")
	contains(t, m.calls(), "tmux new-window -t widgets -c "+m.home+"/widgets/web")
	lacks(t, m.calls(), "new-session")
}

func TestAFailedLookupOpensNothing(t *testing.T) {
	m := newProjects(t)
	m.failing = "tmux list-windows"
	_, status := m.run(dotbin, "projects", "--route", m.home+"/widgets/api")
	equal(t, status, 2)
	lacks(t, m.calls(), "new-")

	m.failing = "tmux new-window"
	_, status = m.run(dotbin, "projects", "--route", m.home+"/widgets/web")
	equal(t, status, 2)
	lacks(t, m.calls(), "new-session")
}

func TestClosingAWindowNeedsAConfirmation(t *testing.T) {
	for _, answer := range [][]string{nil, {"Cancel\n"}} {
		m := newProjects(t)
		m.picks(answer...)
		m.dotbin("projects", "--close", "widgets:1", "api")
		contains(t, m.calls(), "Close tab: api?")
		lacks(t, m.calls(), "kill-window")
	}
	m := newProjects(t)
	m.picks("Close\n")
	m.dotbin("projects", "--close", "widgets:1")
	contains(t, m.calls(), "tmux kill-window -t widgets:1")
}

func TestPickerStaysOpenOnAFailure(t *testing.T) {
	for _, c := range []struct {
		name, failing, shown string
		picks                []string
		status               int
	}{
		{"list", "tmux list-windows", "Could not list projects.", nil, 2},
		{"open", "tmux switch-client", "Could not open/focus project.", []string{"enter\napi\twidgets:1\n"}, 8},
		{"close", "tmux kill-window", "Could not close tab.", []string{"ctrl-d\napi\twidgets:1\n", "Close\n"}, 8},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newProjects(t)
			m.failing = c.failing
			m.picks(c.picks...)
			_, status := m.run(dotbin, "projects")
			equal(t, status, c.status)
			contains(t, m.calls(), c.shown)
		})
	}
}

func TestPickerOpensOnceAndCloses(t *testing.T) {
	m := newProjects(t)
	m.picks("enter\napi\twidgets:1\n")
	m.dotbin("projects")
	equal(t, strings.Count(m.calls(), "switch-client"), 1)
	equal(t, strings.Count("\n"+m.calls(), "\nfzf "), 1)
}

func TestPlayzoneSplitsTheProjectsWindow(t *testing.T) {
	m := newProjects(t)
	m.dotbin("playzone", "open", "widgets", "top", "~/widgets/api", "below", "30%")
	contains(t, m.calls(), "tmux split-window -v -l 30% -t widgets:1 -c "+m.home+"/widgets/api", "tmux send-keys -t widgets:1 top Enter")

	m.forget()
	m.dotbin("playzone", "open", "widgets", "top", "~/widgets/web", "right", "30%")
	contains(t, m.calls(), "tmux new-window -t widgets -c "+m.home+"/widgets/web top")
	lacks(t, m.calls(), "split-window")

	_, status := m.run(dotbin, "playzone", "open", "widgets", "top", "~/widgets/api", "below", "100%")
	equal(t, status, 2)
}
