package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const iconFont = "Library/Fonts/sketchybar-app-font.ttf"

// rebuild runs one part of the setup again, without a plan.
func rebuild(repo, part string) error {
	builds := map[string]func(*setup){"helpers": buildHelpers, "icons": buildIcons, "appswitcher": buildAppSwitcher}
	build, ok := builds[part]
	if !ok {
		return fmt.Errorf("Unknown option: %s (see --help).", part)
	}
	s, err := newSetup(repo, options{platform: "mac"})
	if err != nil {
		return err
	}
	defer s.stopOnSignal()()
	build(s)
	return s.err
}

// buildHelpers compiles SketchyBar's Swift helpers beside their sources. It needs the Xcode Command Line Tools.
func buildHelpers(s *setup) {
	folder := s.inRepo("desktop/sketchybar/helper")
	sources, err := filepath.Glob(folder + "/*.swift")
	if err != nil || len(sources) == 0 {
		s.fail("No Swift helpers in %s", folder)
		return
	}
	for _, source := range sources {
		if name := strings.TrimSuffix(source, ".swift"); filepath.Base(name) != "wifiscan" {
			s.run("swiftc", "-O", source, "-o", name)
		}
	}
	// macOS grants the Location permission a Wi-Fi scan needs only to an app bundle.
	s.bundle(folder+"/WifiScan.app", folder+"/wifiscan.swift", folder+"/wifiscan.plist")
}

func buildAppSwitcher(s *setup) {
	folder := s.inRepo("desktop/appswitcher")
	app := s.inHome("Applications/AppSwitcher.app")
	s.bundle(app, folder+"/main.swift", folder+"/Info.plist")
	if s.err == nil {
		_ = exec.Command("pkill", "-x", "AppSwitcher").Run()
		s.success("Built %s. Double-tap ⌘ to open it.", app)
	}
}

// bundle compiles one Swift file into an app signed for this Mac only.
func (s *setup) bundle(app, source, info string) {
	program := app + "/Contents/MacOS/" + strings.TrimSuffix(filepath.Base(app), ".app")
	s.run("mkdir", "-p", filepath.Dir(program))
	s.run("swiftc", "-O", source, "-o", program)
	s.run("cp", info, app+"/Contents/Info.plist")
	s.run("codesign", "--force", "--sign", "-", app)
}

// buildIcons builds the newest SketchyBar app font and its icon map from source.
func buildIcons(s *setup) {
	if !installed("pnpm") {
		s.fail("pnpm is required to build sketchybar-app-font.")
		return
	}
	checkout := s.inHome(".cache/sketchybar-app-font")
	if exists(checkout + "/.git") {
		s.run("git", "-C", checkout, "pull", "--ff-only")
	} else {
		s.clone("https://github.com/kvndrsslr/sketchybar-app-font.git", checkout)
	}
	s.run("pnpm", "--dir", checkout, "install", "--frozen-lockfile")
	s.run("pnpm", "--dir", checkout, "run", "build")

	iconMap := s.inRepo("desktop/sketchybar/helpers/app_icons.lua")
	s.run("mkdir", "-p", filepath.Dir(s.inHome(iconFont)))
	s.run("cp", checkout+"/dist/sketchybar-app-font.ttf", s.inHome(iconFont))
	s.run("cp", checkout+"/dist/icon_map.lua", iconMap)
	if installed("stylua") {
		s.run("stylua", iconMap)
	}
	if installed("sketchybar") && s.err == nil {
		s.restartBar()
	}
}

// restartBar restarts the process: a config reload keeps the app font it has cached.
func (s *setup) restartBar() {
	service := fmt.Sprintf("gui/%d/homebrew.mxcl.sketchybar", os.Getuid())
	if exec.Command("launchctl", "print", service).Run() == nil {
		s.run("launchctl", "kickstart", "-k", service)
		return
	}
	s.run("sketchybar", "--reload")
	s.info("Restart your SketchyBar process if updated icons are still missing.")
}
