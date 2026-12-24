package main

import "slices"

// A task is one row of the menu. No platforms means every platform.
type task struct {
	id        string
	label     string
	platforms []string
	apply     func(*setup)
}

var (
	macOnly    = []string{"mac"}
	macAndArch = []string{"mac", "arch"}
)

// allTasks is in dependency order: tasks run from top to bottom.
var allTasks = []task{
	{"core", "Essential CLI / Git + search + previews + navigation", nil, coreTask},
	{"git", "Git config + GitHub CLI + delta + gh-dash", nil, gitTask},
	{"fish", "Fish + Starship + Fisher plugins (Atuin on macOS/Arch)", nil, fishTask},
	{"nvim", "Neovim (config requires 0.12+) + build tools", nil, nvimTask},
	{"tmux", "Tmux + TPM + session config", nil, tmuxTask},
	{"emacs", "Emacs + Doom config (Doom install is manual)", nil, emacsTask},
	{"runtimes", "mise version manager + global tool versions + irb config", nil, runtimesTask},
	{"ai", "Claude Code + Codex + OpenCode + rtk, with OMP/Pi config and skills links", nil, aiTask},
	{"cli", "Extra CLI tools + Gum + Television + lint/format tools", macAndArch, cliTask},
	{"ghostty", "Ghostty terminal + config", macAndArch, terminalTask("ghostty")},
	{"alacritty", "Alacritty terminal + config", macAndArch, terminalTask("alacritty")},
	{"nushell", "Nushell + Carapace + config", macAndArch, nushellTask},
	{"fonts", "JetBrains Mono + JetBrains Mono Nerd Font", macAndArch, fontsTask},
	{"yazi", "Yazi file manager + previews + config", macAndArch, yaziTask},
	{"devops", "Docker (OrbStack on macOS) + Kubernetes + Terraform + Azure CLI", macAndArch, devopsTask},
	{"zsh", "Alternative Zsh config + shell tools", macAndArch, zshTask},
	{"editors", "Cursor + Zed + config + VSCodeVim", macAndArch, editorsTask},
	{"agent_hub", "Agent Hub web dashboard + background login service (requires Node 24, Go and Portless)", macOnly, agentHubTask},
	{"desktop", "Spaceman + SketchyBar + Raycast config + bar font", macOnly, desktopTask},
	{"karabiner", "Karabiner Elements + config", macOnly, karabinerTask},
	{"extras", "GoTiengViet + Superfile + configs", macOnly, extrasTask},
	{"apps", "Daily apps / browser + launcher helpers + password manager + work chat (opt-in)", macOnly, appsTask},
	{"security", "Nmap + VPN tools (opt-in; ZAP install is manual)", macOnly, securityTask},
	{"macos", "Preferences / keyboard + trackpad + Finder + screenshots", macOnly, macosTask},
}

func tasksFor(platform string) []task {
	var found []task
	for _, task := range allTasks {
		if task.platforms == nil || slices.Contains(task.platforms, platform) {
			found = append(found, task)
		}
	}
	return found
}
