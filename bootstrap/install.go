package main

import (
	"os"
	"regexp"
	"strings"
)

// The Arch names of packages the other platforms call something else.
var archNames = map[string]string{"gh": "github-cli", "watch": "procps-ng"}

var bloodVersion = regexp.MustCompile(`(?m)^ *toolchain: "([0-9.]+)"$`)

func (s *setup) readyManager() {
	if s.managerReady || s.err != nil {
		return
	}
	s.managerReady = true
	switch s.platform {
	case "debian":
		s.run("sudo", "apt-get", "update")
	case "mac":
		if installed("brew") || findBrew() {
			return
		}
		s.upstreamInstaller("/bin/bash", "homebrew", "https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh")
		if !s.dryRun && s.err == nil && !findBrew() {
			s.fail("Homebrew is not in /opt/homebrew or /usr/local.")
		}
	}
}

func findBrew() bool {
	for _, folder := range []string{"/opt/homebrew", "/usr/local"} {
		if exists(folder + "/bin/brew") {
			addToPath(folder+"/bin", folder+"/sbin")
			return true
		}
	}
	return false
}

func (s *setup) packages(names ...string) {
	if s.linksOnly {
		return
	}
	s.readyManager()
	switch s.platform {
	case "mac":
		s.run(append([]string{"brew", "install"}, names...)...)
	case "debian":
		s.run(append([]string{"sudo", "apt-get", "install"}, names...)...)
	case "arch":
		command := []string{"sudo", "pacman", "-S", "--needed"}
		for _, name := range names {
			if other, ok := archNames[name]; ok {
				name = other
			}
			command = append(command, name)
		}
		s.run(command...)
	}
}

// aur installs packages the official Arch repositories do not have.
func (s *setup) aur(names ...string) {
	if s.linksOnly {
		return
	}
	if !installed("yay") {
		s.run("sudo", "pacman", "-S", "--needed", "base-devel", "git")
		s.clone("https://aur.archlinux.org/yay-bin.git", s.cache+"/yay-bin")
		s.runIn(s.cache+"/yay-bin", "makepkg", "-si", "--noconfirm")
	}
	// Build with system toolchains: mise shims refuse the untrusted mise.toml inside AUR sources.
	path := strings.ReplaceAll(os.Getenv("PATH"), s.home+"/.local/share/mise/shims:", "")
	s.run(append([]string{"env", "PATH=" + path, "yay", "-S", "--needed", "--answerdiff", "None", "--answerclean", "None"}, names...)...)
}

func (s *setup) casks(names ...string) {
	if s.linksOnly {
		return
	}
	s.readyManager()
	s.run(append([]string{"brew", "install", "--cask"}, names...)...)
}

// appCask skips an app installed by hand: Homebrew refuses its cask.
func (s *setup) appCask(app, cask string) {
	if !exists("/Applications/" + app + ".app") {
		s.casks(cask)
	}
}

// upstreamInstaller downloads a project's own install script, then runs it with a shell.
func (s *setup) upstreamInstaller(shell, name, url string, args ...string) {
	script := s.cache + "/" + name + "-install.sh"
	s.run("mkdir", "-p", s.cache)
	s.run("curl", "-fsSL", url, "-o", script)
	s.run(append([]string{shell, script}, args...)...)
}

// dotbin builds the commands behind tmux, Rex, Cursor, SketchyBar and scripts/ into ~/.local/bin.
func (s *setup) dotbin() {
	if s.linksOnly || s.dotbinBuilt || s.err != nil {
		return
	}
	s.dotbinBuilt = true
	folder := s.inRepo("blood/dotbin")
	compiler := s.bloodCompiler(folder)
	s.run("mkdir", "-p", s.inHome(".local/bin"))
	s.bloodBuild(compiler, folder, "dotbin.main", s.inHome(".local/bin/dotbin"))
}

// bloodCompiler returns the compiler that a package pins, after installing it when it is missing.
func (s *setup) bloodCompiler(folder string) string {
	if s.err != nil {
		return ""
	}
	text, err := os.ReadFile(folder + "/package.blood")
	if err != nil {
		s.err = err
		return ""
	}
	found := bloodVersion.FindSubmatch(text)
	if found == nil {
		s.fail("No toolchain version in %s/package.blood", folder)
		return ""
	}
	version := string(found[1])
	// Blood links with Clang 16+. macOS gets it from the Xcode Command Line Tools.
	if s.platform != "mac" {
		s.packages("clang")
	}
	compiler := s.inHome(".blood/toolchains/v" + version + "/blood")
	if !exists(compiler) {
		// It verifies the archive's SHA-256. Homebrew and the AUR lag behind the pin.
		url := "https://raw.githubusercontent.com/anomalyco/blood/v" + version + "/tools/install/install.sh"
		s.upstreamInstaller("sh", "blood", url, "--version", version)
	}
	return compiler
}

// bloodBuild renames the new binary into place: macOS kills a running one whose file is rewritten.
func (s *setup) bloodBuild(compiler, folder, entry, binary string, flags ...string) {
	s.runIn(folder, append([]string{compiler, "build", entry, "-o", binary + ".new"}, flags...)...)
	s.run("mv", "-f", binary+".new", binary)
}

// bloodTools installs the Blood ports of ripgrep, fd, jq and du that the configs call.
func (s *setup) bloodTools() {
	if s.linksOnly {
		return
	}
	switch s.platform {
	case "mac":
		s.packages("anomalyco/tap/bgrep", "anomalyco/tap/bfd", "anomalyco/tap/bjq", "anomalyco/tap/bdu")
	case "arch":
		s.aur("bgrep-bin", "bfd-bin", "bjq-bin", "bdu-bin")
	case "debian": // No package there, so the originals answer to the names; the flags match.
		s.packages("ripgrep", "fd-find", "jq")
		s.link("/usr/bin/rg", s.inHome(".local/bin/bgrep"))
		s.link("/usr/bin/fdfind", s.inHome(".local/bin/bfd"))
		s.link("/usr/bin/jq", s.inHome(".local/bin/bjq"))
		s.link("/usr/bin/du", s.inHome(".local/bin/bdu"))
	}
}

func (s *setup) mise() {
	switch {
	case s.linksOnly:
	case s.platform != "debian":
		s.packages("mise")
	case !installed("mise"):
		s.upstreamInstaller("sh", "mise", "https://mise.run")
	}
}
