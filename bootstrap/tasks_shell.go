package main

import (
	"os/exec"
	"strings"
)

func coreTask(s *setup) {
	if s.platform == "debian" {
		s.packages("git", "curl", "ripgrep", "fd-find", "bat", "fzf", "jq", "zoxide", "unzip")
		if !s.linksOnly {
			s.link("/usr/bin/fdfind", s.inHome(".local/bin/fd"))
			s.link("/usr/bin/batcat", s.inHome(".local/bin/bat"))
		}
	} else {
		s.packages("git", "curl", "ripgrep", "fd", "bat", "fzf", "jq", "zoxide", "unzip")
	}
	s.bloodTools()
	s.dotbin() // most of scripts/
	s.linkConfig("scripts", "scripts")
}

func gitTask(s *setup) {
	s.packages("git", "gh", "git-delta")
	s.linkConfig("tools/gh-dash", "gh-dash")
	s.linkHome("tools/git/.gitconfig", ".gitconfig")
	s.linkHome("tools/git/.gitignore_global", ".gitignore_global")
	if s.linksOnly || s.err != nil {
		return
	}
	extension := "dlvhdr/gh-dash"
	switch {
	case s.dryRun:
		s.info("gh-dash is installed only when GitHub CLI is already authenticated.")
	case exec.Command("gh", "auth", "status").Run() != nil:
		s.info("Run gh auth login, then gh extension install %s.", extension)
		return
	default:
		list, err := exec.Command("gh", "extension", "list").Output()
		if s.err = commandFailure(err); strings.Contains(string(list), extension) {
			return
		}
	}
	s.run("gh", "extension", "install", extension)
}

func fishTask(s *setup) {
	if s.platform == "debian" {
		s.packages("fish", "starship", "curl")
	} else {
		s.packages("fish", "starship", "atuin", "curl", "eza")
	}
	s.linkConfig("shell/fish", "fish")
	s.linkConfig("shell/atuin", "atuin")
	s.linkConfig("shell/starship/config.toml", "starship.toml")
	// Fisher refuses to install over plugin files it has no record of, so install only once.
	if !s.linksOnly && !exists(s.inRepo("shell/fish/fisherman/functions")) {
		update := "set -g fisher_path $argv[1]/fisherman; source $argv[1]/functions/fisher.fish; fisher update"
		s.run("fish", "--no-config", "-c", update, s.inRepo("shell/fish"))
	}
}

func zshTask(s *setup) {
	s.packages("mise", "television", "starship", "atuin", "zoxide", "pyenv")
	if s.platform != "mac" {
		s.packages("zsh")
	}
	s.linkHome("shell/zsh/.zshrc", ".zshrc")
}

func nushellTask(s *setup) {
	s.packages("nushell", "starship", "atuin", "zoxide")
	if s.platform == "mac" {
		s.packages("carapace")
	} else {
		s.aur("carapace-bin")
	}
	s.saveOutput(s.cache+"/atuin.nu", "atuin", "init", "nu")
	s.saveOutput(s.cache+"/zoxide.nu", "zoxide", "init", "nushell")
	s.link(s.cache+"/atuin.nu", s.inHome(".local/share/atuin/init.nu"))
	s.link(s.cache+"/zoxide.nu", s.inHome(".zoxide.nu"))
	if s.platform != "mac" {
		s.linkConfig("shell/nushell", "nushell")
		return
	}
	// macOS keeps history and vendor files beside the config, so link the two files only.
	for _, file := range []string{"config.nu", "env.nu"} {
		s.linkHome("shell/nushell/"+file, "Library/Application Support/nushell/"+file)
	}
}

func runtimesTask(s *setup) {
	s.mise()
	s.linkConfig("shell/mise/config.toml", "mise/config.toml")
	// mise installs this list of global npm tools with every Node version.
	s.linkHome("shell/mise/default-npm-packages", ".default-npm-packages")
	if !s.linksOnly {
		s.run("mise", "install")
	}
	s.linkHome("tools/irb/.irbrc", ".irbrc")
}

func cliTask(s *setup) {
	s.packages("gum", "television", "starship", "atuin", "eza", "bottom", "procs", "dust", "sd", "xh", "chafa", "tokei",
		"shellcheck", "shfmt", "stylua", "watch", "hurl", "lazygit", "lazydocker")
	s.linkConfig("terminals/neofetch", "neofetch")
	s.linkConfig("terminals/tuicr", "tuicr")
	if s.platform == "mac" {
		s.packages("joshmedeski/sesh/sesh", "serpl", "crit", "mole", "tuxedo", "uv", "imagemagick", "agavra/tap/tuicr", "atlassian/acli/acli")
		return
	}
	s.packages("serpl", "tuicr", "uv", "imagemagick")
	s.aur("sesh-bin", "crit", "tuxedo-bin", "acli-bin")
}

func yaziTask(s *setup) {
	s.packages("yazi", "ffmpeg", "poppler", "jq", "fd", "ripgrep", "fzf", "zoxide")
	s.linkConfig("tools/yazi", "yazi")
}

func devopsTask(s *setup) {
	if s.platform == "mac" {
		s.appCask("OrbStack", "orbstack")
		s.packages("lazydocker", "helm", "kubectx", "k9s", "kubernetes-cli", "azure-cli", "azure/kubelogin/kubelogin",
			"danielfoehrkn/switch/switcher", "tfenv", "hashicorp/tap/terraform-ls", "hashicorp/tap/vault")
		s.linkHome("tools/k9s", "Library/Application Support/k9s")
		return
	}
	s.packages("docker", "docker-compose", "lazydocker", "helm", "kubectx", "k9s", "kubectl", "azure-cli", "vault")
	s.aur("tfenv", "terraform-ls", "kubeswitch")
	s.linkConfig("tools/k9s", "k9s")
}

func securityTask(s *setup) {
	s.packages("nmap", "openconnect", "openvpn")
	s.info("Install ZAP manually: https://www.zaproxy.org/download/ (Homebrew cask is disabled).")
}
