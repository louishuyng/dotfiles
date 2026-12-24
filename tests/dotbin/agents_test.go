package dotbin

import "testing"

const (
	busy    = "✢ Embellishing… (1m 14s · ↓ 4.1k tokens)"
	idle    = "❯ "
	blocked = "Do you want to proceed?"

	offScreen = "%1|claude|api|0\n"
	onScreen  = "%1|claude|api|1\n"
)

func newAgents(t *testing.T) *machine {
	m := newMachine(t)
	m.front("Ghostty")
	return m
}

func (m *machine) front(app string) {
	m.answers("lsappinfo", `"LSDisplayName"="`+app+"\"\n")
	m.answers("lsappinfo front", "ASN:0x0-0x1:\n")
}

// sees is one tick of the status bar while tmux shows this pane.
func (m *machine) sees(pane, screen string) string {
	m.t.Helper()
	m.answers("tmux list-panes", pane)
	m.answers("tmux capture-pane", screen)
	return m.dotbin("agents", "--list")
}

func TestAgentStates(t *testing.T) {
	m := newAgents(t)
	equal(t, m.sees(offScreen, idle), "%1\tidle\tapi\n")
	equal(t, m.dotbin("agents"), "")
	equal(t, m.sees(offScreen, busy), "%1\tbusy\tapi\n")
	contains(t, m.dotbin("agents"), "#[fg=blue]", "1")
	equal(t, m.sees(offScreen, blocked), "%1\tblocked\tapi\n")
	contains(t, m.dotbin("agents"), "#[fg=yellow]", "api")
	equal(t, m.sees("%2|fish|logs|0\n", busy), "")
}

func TestAFinishedAgentIsDoneUntilItIsSeen(t *testing.T) {
	m := newAgents(t)
	m.sees(offScreen, busy)
	equal(t, m.sees(offScreen, idle), "%1\tdone\tapi\n")
	equal(t, m.sees(offScreen, idle), "%1\tdone\tapi\n")
	m.front("Google Chrome")
	equal(t, m.sees(onScreen, idle), "%1\tdone\tapi\n")
	m.front("Ghostty")
	equal(t, m.sees(onScreen, idle), "%1\tidle\tapi\n")
}

func TestBannersFollowTheAgent(t *testing.T) {
	m := newAgents(t)
	m.sees(offScreen, blocked)
	m.eventually("-group agent-%1")
	contains(t, m.calls(), "-sound Ping")
	m.sees(onScreen, idle)
	m.eventually("-remove agent-%1")

	m = newAgents(t)
	m.sees(offScreen, busy)
	m.sees(offScreen, idle)
	m.eventually("-sound Glass")
}
