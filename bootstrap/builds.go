package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// buildHelpers builds barkit, the part of SketchyBar's bar that calls Apple's frameworks.
func buildHelpers(s *setup) {
	source := s.inRepo("blood/barkit")
	folder := s.inRepo("desktop/sketchybar/helper")
	compiler := s.bloodCompiler(source)
	s.runIn(source, compiler, "pkg", "fetch")
	s.bloodBuild(compiler, source, "barkit.main", folder+"/barkit")

	// macOS grants the Location permission a Wi-Fi scan needs only to an app bundle.
	app := folder + "/WifiScan.app"
	s.run("mkdir", "-p", app+"/Contents/MacOS")
	s.bloodBuild(compiler, source, "barkit.wifiscan.main", app+"/Contents/MacOS/WifiScan")
	s.sign(app, folder+"/wifiscan.plist")
}

func buildAppSwitcher(s *setup) {
	folder := s.inRepo("desktop/appswitcher")
	app := s.inHome("Applications/AppSwitcher.app")
	program := app + "/Contents/MacOS/AppSwitcher"
	compiler := s.bloodCompiler(folder)
	s.runIn(folder, compiler, "pkg", "fetch")
	s.run("mkdir", "-p", filepath.Dir(program), app+"/Contents/Resources")
	s.bloodBuild(compiler, folder, "appswitcher.main", program)
	s.run("cp", folder+"/AppIcon.icns", app+"/Contents/Resources/AppIcon.icns")
	s.sign(app, folder+"/Info.plist")
	if s.err == nil {
		_ = exec.Command("pkill", "-x", "AppSwitcher").Run()
		s.success("Built %s. Press both ⌘ keys to open it.", app)
	}
}

// sign completes an app bundle and signs it for this Mac only.
func (s *setup) sign(app, info string) {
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
