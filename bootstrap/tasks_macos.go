package main

func desktopTask(s *setup) {
	s.casks("anomalyco/tap/spaceman", "sf-symbols", "font-sf-mono-nerd-font-ligaturized", "font-jetbrains-mono-nerd-font")
	s.appCask("Raycast", "raycast")
	s.appCask("Tailscale", "tailscale-app") // the bar's network popup reads it
	// buildIcons puts a newer font at the same path.
	if !exists(s.inHome(iconFont)) {
		s.casks("font-sketchybar-app-font")
	}
	s.packages("felixkratz/formulae/sketchybar", "media-control", "coreutils")
	if !s.linksOnly {
		buildHelpers(s)
		s.dotbin() // the whole bar
		s.bloodTools()
	}
	s.linkHome("desktop/spaceman/config.toml", "Library/Application Support/Spaceman/config.toml")
	s.linkConfig("desktop/sketchybar", "sketchybar")
	s.linkConfig("raycast", "raycast")
}

func karabinerTask(s *setup) {
	s.casks("karabiner-elements")
	s.linkConfig("desktop/karabiner", "karabiner")
}

func extrasTask(s *setup) {
	s.appCask("GoTiengViet", "gotiengviet")
	s.packages("superfile")
	s.linkHome("tools/superfile/config.toml", "Library/Application Support/superfile/config.toml")
}

func appsTask(s *setup) {
	s.appCask("Aside", "aside")
	s.appCask("Homerow", "homerow")
	s.appCask("CleanShot X", "cleanshot")
	s.appCask("Scroll Reverser", "scroll-reverser")
	s.appCask("One Switch", "one-switch")
	s.appCask("1Password", "1password")
	s.casks("1password-cli")
	s.appCask("Claude", "claude")
	s.appCask("Slack", "slack")
	s.appCask("Linear", "linear-linear")
	s.appCask("Notion", "notion")
	s.appCask("Inkdrop", "inkdrop")
	s.appCask("Figma", "figma")
	s.appCask("Hex", "anomalyco/tap/hex")
}

func macosTask(s *setup) {
	if s.linksOnly {
		return
	}
	s.run("defaults", "write", "-g", "InitialKeyRepeat", "-int", "10")
	s.run("defaults", "write", "-g", "KeyRepeat", "-int", "1")
	s.run("defaults", "write", "-g", "NSAutomaticSpellingCorrectionEnabled", "-bool", "false")
	s.run("defaults", "write", "com.apple.AppleMultitouchTrackpad", "Clicking", "-bool", "true")
	s.run("defaults", "write", "com.apple.finder", "DisableAllAnimations", "-bool", "true")
	s.run("defaults", "write", "com.apple.dock", "mru-spaces", "-bool", "false")
	s.run("mkdir", "-p", s.inHome("Screen Shots"))
	s.run("defaults", "write", "com.apple.screencapture", "location", "-string", s.inHome("Screen Shots"))
}
