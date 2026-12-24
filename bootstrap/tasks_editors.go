package main

func nvimTask(s *setup) {
	command := []string{"nvim"}
	if s.platform == "debian" {
		s.packages("curl", "build-essential", "cmake", "ninja-build", "unzip")
		s.mise()
		if !s.linksOnly {
			s.run("mise", "use", "--global", "neovim@latest")
			command = []string{"mise", "exec", "neovim", "--", "nvim"}
		}
	} else {
		s.packages("neovim", "cmake", "ninja")
	}
	if s.dryRun {
		s.info("Requires nvim >= 0.12 before linking (no plugins are downloaded here).")
	} else {
		if !installed(command[0]) {
			s.fail("Install Neovim >= 0.12 before linking its config.")
		}
		check := `lua if vim.fn.has("nvim-0.12") == 0 then print("Config requires Neovim >= 0.12; install a current upstream release."); vim.cmd("cquit") end`
		s.run(append(command, "--headless", "-u", "NONE", "-i", "NONE", "--noplugin", "-c", check, "-c", "qa")...)
	}
	s.linkConfig("nvim", "nvim")
}

func emacsTask(s *setup) {
	s.packages("emacs")
	s.linkHome("editors/doom", ".doom.d")
	s.linkHome("editors/ideavim/.ideavimrc", ".ideavimrc")
}

func editorsTask(s *setup) {
	cursor := "/Applications/Cursor.app/Contents/Resources/app/bin/cursor"
	settings := s.inHome("Library/Application Support/Cursor/User")
	if s.platform == "mac" {
		s.appCask("Cursor", "cursor")
		s.appCask("Zed", "zed")
	} else {
		s.packages("zed")
		s.aur("cursor-bin")
		cursor = "cursor"
		settings = s.config + "/Cursor/User"
	}
	for _, file := range []string{"settings.json", "keybindings.json", "tasks.json"} {
		s.link(s.inRepo("editors/cursor/"+file), settings+"/"+file)
	}
	s.linkConfig("editors/zed/mappings.json", "zed/keymap.json")
	s.linkConfig("editors/zed/settings.json", "zed/settings.json")
	s.dotbin() // Cursor's project picker
	if !s.linksOnly {
		s.run(cursor, "--install-extension", "vscodevim.vim")
	}
}
