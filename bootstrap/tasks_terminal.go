package main

func tmuxTask(s *setup) {
	s.packages("tmux", "git")
	switch s.platform {
	case "mac":
		s.packages("joshmedeski/sesh/sesh", "nklmilojevic/sofka/sofka", "urlview")
		// Herdr ships its own installer too; keep whichever copy is already on PATH.
		if !installed("herdr") {
			s.packages("herdr")
		}
		s.appCask("Herdr", "herdr-app")
		s.appCask("Rex", "rex-app")
	case "arch":
		s.aur("sesh-bin", "sofka", "urlview", "herdr-bin")
	}
	s.linkHome("terminals/tmux/.tmux.conf", ".tmux.conf")
	s.dotbin()
	s.linkConfig("terminals/sesh", "sesh")
	s.linkConfig("terminals/herdr/config.toml", "herdr/config.toml")
	s.linkConfig("terminals/sofka/config.toml", "sofka/config.toml")
	s.linkHome("terminals/herdr-projects", ".herdr-projects/settings")
	s.linkHerdrApp("keys.json")
	s.linkConfig("terminals/rex", "rex")
	for _, mod := range []string{
		"prefix", "sessions", "issues", "retro-spaces", "retro-agents", "retro-menu", "retro-new-menu",
		"pixel-spaces", "pixel-picker", "pixel-chrome", "lx-agents", "lx-chrome", "tmux-tabs",
	} {
		s.linkHerdrApp("mods/" + mod)
	}
	for _, theme := range []string{"phosphor", "arcade", "arcade-day"} {
		s.linkHerdrApp("themes/" + theme + ".json")
	}
	s.linkHerdrApp("layouts/retro.json")
	s.linkHerdrApp("layouts/main-pixel.json")
	if !s.linksOnly {
		s.clone("https://github.com/tmux-plugins/tpm", s.inHome(".tmux/plugins/tpm"))
	}
}

// linkHerdrApp links into ~/.config: Herdr's app does not read XDG_CONFIG_HOME.
func (s *setup) linkHerdrApp(path string) {
	s.linkHome("terminals/herdr-app/"+path, ".config/herdr-app/"+path)
}

func terminalTask(name string) func(*setup) {
	return func(s *setup) {
		if s.platform == "mac" {
			s.casks(name)
		} else {
			s.packages(name)
		}
		s.linkConfig("terminals/"+name, name)
	}
}

func fontsTask(s *setup) {
	if s.platform == "mac" {
		s.casks("font-jetbrains-mono-nerd-font", "font-jetbrains-mono")
	} else {
		s.packages("ttf-jetbrains-mono-nerd", "ttf-jetbrains-mono")
	}
}
