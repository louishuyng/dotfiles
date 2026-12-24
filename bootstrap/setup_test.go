package main

import (
	"os"
	"strings"
	"testing"
)

func TestEveryTaskPreviewsOnEveryPlatformWithoutSideEffects(t *testing.T) {
	for _, platform := range []string{"mac", "arch", "debian"} {
		m := newMachine(t)
		m.passes("--platform", platform, "--help")
		var ids []string
		for line := range strings.Lines(m.passes("--platform", platform, "--list")) {
			id, _, _ := strings.Cut(line, " ")
			ids = append(ids, id)
		}
		out := m.passes("--platform", platform, "--tasks", strings.Join(ids, ","), "--dry-run", "--backup", "--plain")
		expectOutput(t, out, "No changes made.")
		if calls := m.calls(); calls != "" {
			t.Errorf("%s preview called %s", platform, calls)
		}
		left, _ := os.ReadDir(m.home)
		if len(left) > 0 {
			t.Errorf("%s preview wrote %v", platform, left)
		}
		expectMissing(t, m.config, m.state, m.cache)
	}
}

func TestPlatformIsDetectedUnlessGiven(t *testing.T) {
	m := newMachine(t)
	if m.passes("--list") != m.passes("--platform", "mac", "--list") {
		t.Error("Darwin is not mac")
	}
	m.os = "Linux" // both package managers are there, and Arch comes first
	if m.passes("--list") != m.passes("--platform", "arch", "--list") {
		t.Error("Linux with pacman is not arch")
	}
	m.os = "Plan9"
	expectOutput(t, m.fails("--list"), "Unsupported system")
}

func TestCheckoutMayLiveAnywhere(t *testing.T) {
	m := newMachine(t)
	repo := m.repo
	m.repo = m.root() + "/checkout with spaces"
	m.write(m.repo+"/bootstrap/bootstrap.sh", "")
	m.symlink(repo+"/shell", m.repo+"/shell")
	m.symlink(repo+"/nvim", m.repo+"/nvim")
	out := m.passes("--platform", "mac", "--tasks", "fish,nvim", "--dry-run", "--plain")
	expectOutput(t, out, "Repository: "+m.repo)
	if calls := m.calls(); calls != "" {
		t.Errorf("preview called %s", calls)
	}
}

func TestExistingAgentConfigIsBackedUpAndRuntimeStateKept(t *testing.T) {
	for _, platform := range []string{"mac", "arch", "debian"} {
		m := newMachine(t)
		if platform != "mac" {
			m.os = "Linux"
		}
		agent := m.home + "/.omp/agent"
		managed := m.home + "/.local/share/agent-hub/skills/omp"
		m.write(agent+"/config.yml", "local preferences")
		m.write(agent+"/mcp.json", "private MCP headers")
		m.write(agent+"/sessions/keep.jsonl", "saved conversation")
		m.write(agent+"/agent.db", "local database")
		m.folder(managed)
		m.symlink(managed, agent+"/skills")

		links := []string{"--platform", platform, "--tasks", "ai", "--links-only", "--yes"}
		m.fails(links...)
		expectText(t, agent+"/config.yml", "local preferences")
		expectText(t, agent+"/mcp.json", "private MCP headers")
		expectMissing(t, m.state)

		m.passes(append(links, "--backup")...)
		expectText(t, m.saved(".omp/agent/config.yml"), "local preferences")
		expectText(t, m.saved(".omp/agent/mcp.json"), "private MCP headers")
		expectLink(t, agent+"/config.yml", m.repo+"/ai/config/native-omp.yml")
		expectLink(t, agent+"/mcp.json", m.repo+"/ai/config/native-omp-mcp.json")
		expectLink(t, agent+"/keybindings.yml", m.repo+"/ai/config/native-omp-keybindings.yml")
		expectLink(t, agent+"/AGENTS.md", m.repo+"/ai/AGENTS.md")
		expectLink(t, agent+"/skills", managed)
		expectText(t, agent+"/sessions/keep.jsonl", "saved conversation")
		expectText(t, agent+"/agent.db", "local database")

		m.passes(links...)
		if m.backups() != 1 {
			t.Errorf("%s: a second run made another backup", platform)
		}
		m.remove(agent + "/skills")
		m.passes(links...)
		expectLink(t, agent+"/skills", m.repo+"/ai/skills")
		if calls := m.calls(); calls != "" {
			t.Errorf("%s: linking called %s", platform, calls)
		}
	}
}

func TestBadArgumentsAndForeignPlatformsAreRefused(t *testing.T) {
	m := newMachine(t)
	for _, tasks := range []string{"unknown", "fish,,git", "fish,", ",fish", "fish\nmacos", "__list"} {
		m.fails("--platform", "mac", "--tasks", tasks, "--dry-run")
	}
	m.fails("--platform", "mac", "--tasks")
	m.fails("--platform", "mac", "--yes")
	m.fails("--platform", "mac", "--bad-option")
	m.fails("no-such-part")
	m.passes("--platform", "mac", "--tasks", "macos", "--links-only", "--yes")
	if calls := m.calls(); calls != "" {
		t.Errorf("called %s", calls)
	}
	out := m.fails("--platform", "arch", "--tasks", "fish", "--links-only", "--yes")
	expectOutput(t, out, "Cannot apply arch setup on Darwin")
}

func TestConflictsAreBackedUpOnce(t *testing.T) {
	m := newMachine(t)
	fish := m.config + "/fish"
	m.write(fish+"/config.fish", "keep my config")
	links := []string{"--platform", "mac", "--links-only", "--yes", "--tasks"}
	expectOutput(t, m.fails(append(links, "fish")...), "Conflicting configs found")
	expectText(t, fish+"/config.fish", "keep my config")
	expectMissing(t, m.state)

	m.passes(append(links, "fish", "--backup")...)
	expectLink(t, fish, m.repo+"/shell/fish")
	expectText(t, m.saved(fish+"/config.fish"), "keep my config")

	expectOutput(t, m.passes(append(links, "fish,fish")...), "[1/1] fish", "Already linked:")
	if m.backups() != 1 {
		t.Error("a second run made another backup")
	}
	if calls := m.calls(); calls != "" {
		t.Errorf("linking called %s", calls)
	}
}

func TestDanglingLinkIsBackedUp(t *testing.T) {
	m := newMachine(t)
	m.config = m.home + "/.config"
	m.folder(m.config)
	m.symlink("/missing/fish", m.config+"/fish")
	m.passes("--platform", "mac", "--tasks", "fish", "--links-only", "--backup", "--yes")
	expectLink(t, m.config+"/fish", m.repo+"/shell/fish")
	expectLink(t, m.saved(".config/fish"), "/missing/fish")
}

func TestFailedLinkRestoresTheConfig(t *testing.T) {
	m := newMachine(t)
	m.write(m.config+"/fish/config.fish", "restore me")
	m.failures = "ln -s " + m.repo + "/shell/fish"
	out := m.fails("--platform", "mac", "--tasks", "fish", "--links-only", "--backup", "--yes")
	expectOutput(t, out, "previous config was restored")
	expectText(t, m.config+"/fish/config.fish", "restore me")
}

func TestFailedPackageStopsWithARetryCommand(t *testing.T) {
	m := newMachine(t)
	m.failures = "brew"
	out := m.fails("--platform", "mac", "--tasks", "core", "--yes")
	expectOutput(t, out, "core failed (exit 19)", "--tasks core")
	expectMissing(t, m.config+"/scripts")
}

func TestOldNeovimIsNotLinked(t *testing.T) {
	m := newMachine(t)
	m.failures = "nvim"
	expectOutput(t, m.fails("--platform", "mac", "--tasks", "nvim", "--links-only", "--yes"), "nvim failed")
	expectMissing(t, m.config+"/nvim")
}

func TestGitHubExtensionWaitsForSignIn(t *testing.T) {
	m := newMachine(t)
	m.failures = "gh"
	expectOutput(t, m.passes("--platform", "mac", "--tasks", "git", "--yes"), "Run gh auth login")
	if strings.Contains(m.calls(), "gh extension install") {
		t.Error("installed an extension without a sign-in")
	}
}

func TestShellInitKeepsItsLastGoodOutput(t *testing.T) {
	m := newMachine(t)
	nushell := []string{"--platform", "mac", "--tasks", "nushell", "--backup", "--yes"}
	m.passes(nushell...)
	cache := m.cache + "/dotfiles-bootstrap"
	expectText(t, cache+"/atuin.nu", "# atuin init")
	expectText(t, cache+"/zoxide.nu", "# zoxide init")
	m.failures = "atuin"
	expectOutput(t, m.fails(nushell...), "nushell failed")
	expectText(t, cache+"/atuin.nu", "# atuin init")
}

func TestLinuxUsesTheSameLinks(t *testing.T) {
	for _, platform := range []string{"arch", "debian"} {
		m := newMachine(t)
		m.os = "Linux"
		m.passes("--platform", platform, "--tasks", "core", "--links-only", "--yes")
		expectLink(t, m.config+"/scripts", m.repo+"/scripts")
	}
	m := newMachine(t)
	m.os = "Linux"
	m.passes("--platform", "debian", "--tasks", "nvim", "--yes")
	expectOutput(t, m.calls(), "mise use --global neovim@latest")
	expectLink(t, m.config+"/nvim", m.repo+"/nvim")
}

func TestNewIconsRestartTheBar(t *testing.T) {
	m := newMachine(t)
	repo := m.repo
	m.repo = m.root() + "/checkout"
	m.write(m.repo+"/bootstrap/bootstrap.sh", "")
	m.folder(m.repo + "/desktop/sketchybar/helpers")
	font := m.home + "/.cache/sketchybar-app-font"
	m.folder(font + "/.git")
	m.write(font+"/dist/sketchybar-app-font.ttf", "font")
	m.write(font+"/dist/icon_map.lua", "icons")

	m.passes("icons")
	expectText(t, m.home+"/"+iconFont, "font")
	expectText(t, m.repo+"/desktop/sketchybar/helpers/app_icons.lua", "icons")
	expectOutput(t, m.calls(), "launchctl kickstart -k gui/")

	m.failures = "launchctl kickstart"
	m.fails("icons")

	m.remove(m.root() + "/commands")
	m.failures = "launchctl print"
	expectOutput(t, m.passes("icons"), "Restart your SketchyBar process")
	expectOutput(t, m.calls(), "sketchybar --reload")
	m.repo = repo
}
