package main

func tmuxTask(s *setup) {
	s.packages("tmux", "git")
	switch s.platform {
	case "mac":
		s.packages("joshmedeski/sesh/sesh", "nklmilojevic/sofka/sofka", "urlview")
		s.appCask("Rex", "rex-app")
	case "arch":
		s.aur("sesh-bin", "sofka", "urlview")
	}
	s.linkHome("terminals/tmux/.tmux.conf", ".tmux.conf")
	s.dotbin()
	s.linkConfig("terminals/sesh", "sesh")
	s.linkConfig("terminals/sofka/config.toml", "sofka/config.toml")
	s.linkConfig("terminals/rex", "rex")
	if !s.linksOnly {
		s.clone("https://github.com/tmux-plugins/tpm", s.inHome(".tmux/plugins/tpm"))
	}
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
