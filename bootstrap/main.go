// The setup program behind bootstrap.sh: choose tasks, review the plan, then apply it.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const usage = `Usage: bash bootstrap/bootstrap.sh [options]

Choose tasks, review the plan, then apply it. With no options, a terminal
opens the setup screen; --tasks, --list, --dry-run, --yes, and --plain skip it.

  --tasks ID,ID   Select tasks without the menu (see --list)
  --list         Show tasks available for this platform
  --dry-run      Print commands and conflicts; change nothing
  --links-only   Link selected configs without installing packages/plugins
  --backup       Preserve conflicting configs in a dated backup, then link
  --yes          Apply the reviewed plan without a confirmation prompt
  --plain        Use numbered prompts instead of the setup screen
  --platform ID  Preview mac, arch, or debian instead of the detected system
  --help         Show this help

Examples:
  bash bootstrap/bootstrap.sh
  bash bootstrap/bootstrap.sh --tasks core,git,fish,nvim,tmux --dry-run
  bash bootstrap/bootstrap.sh --tasks git,ai --links-only --backup

Rebuild one part:
  bash bootstrap/bootstrap.sh helpers      SketchyBar's barkit and Wi-Fi app
  bash bootstrap/bootstrap.sh icons        SketchyBar's app font and icon map
  bash bootstrap/bootstrap.sh muoi         Muỗi, the app switcher
`

var taskList = regexp.MustCompile(`^[a-z][a-z0-9_]*(,[a-z][a-z0-9_]*)*$`)

type options struct {
	platform  string
	requested string
	list      bool
	help      bool
	screen    bool
	dryRun    bool
	yes       bool
	backup    bool
	linksOnly bool
}

func main() {
	os.Exit(start(os.Args[1:]))
}

func start(args []string) int {
	err := execute(args)
	if err == nil {
		return 0
	}
	if code, ok := errors.AsType[exitCode](err); ok {
		return int(code)
	}
	fmt.Fprintf(os.Stderr, "  [FAIL] %v\n", err)
	return 1
}

// exitCode ends the program after its message has been printed.
type exitCode int

func (code exitCode) Error() string { return fmt.Sprintf("exit %d", int(code)) }

func execute(args []string) error {
	repo, err := checkout()
	if err != nil {
		return err
	}
	if len(args) == 1 && !strings.HasPrefix(args[0], "-") {
		return rebuild(repo, args[0])
	}
	opts, err := parse(args)
	if err != nil {
		return err
	}
	if opts.platform == "" {
		if opts.platform, err = detectPlatform(); err != nil {
			return err
		}
	}
	if opts.help {
		fmt.Print(usage)
		return nil
	}
	if opts.list {
		for _, task := range tasksFor(opts.platform) {
			fmt.Printf("%s | %s\n", task.id, task.label)
		}
		return nil
	}
	if opts.screen && isTerminal() && os.Getenv("TERM") != "dumb" && os.Getenv("TERM") != "" {
		return openScreen(opts)
	}
	return setUp(repo, opts)
}

// checkout is the repository this program was built from: bootstrap.sh and `go -C bootstrap run .` both start it in bootstrap/.
func checkout() (string, error) {
	here, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if here, err = filepath.EvalSymlinks(here); err != nil {
		return "", err
	}
	if !exists(filepath.Join(here, "bootstrap.sh")) {
		return "", errors.New("Run bash bootstrap/bootstrap.sh.")
	}
	return filepath.Dir(here), nil
}

func parse(args []string) (options, error) {
	opts := options{screen: true}
	for i := 0; i < len(args); i++ {
		value := ""
		if i+1 < len(args) {
			value = args[i+1]
		}
		switch args[i] {
		case "--platform":
			if !slices.Contains([]string{"mac", "arch", "debian"}, value) {
				return opts, errors.New("--platform needs mac, arch, or debian.")
			}
			opts.platform = value
			i++
		case "--tasks":
			if value == "" || strings.HasPrefix(value, "--") {
				return opts, errors.New("--tasks needs comma-separated task IDs.")
			}
			if opts.requested != "" {
				return opts, errors.New("Pass --tasks only once.")
			}
			opts.requested, opts.screen = value, false
			i++
		case "--dry-run":
			opts.dryRun, opts.screen = true, false
		case "--yes":
			opts.yes, opts.screen = true, false
		case "--list":
			opts.list, opts.screen = true, false
		case "--help", "-h":
			opts.help, opts.screen = true, false
		case "--plain":
			opts.screen = false
		case "--links-only":
			opts.linksOnly = true
		case "--backup":
			opts.backup = true
		default:
			return opts, fmt.Errorf("Unknown option: %s (see --help).", args[i])
		}
	}
	return opts, nil
}

func detectPlatform() (string, error) {
	out, _ := exec.Command("uname", "-s").Output()
	system := strings.TrimSpace(string(out))
	switch {
	case system == "Darwin":
		return "mac", nil
	case system == "Linux" && installed("pacman"):
		return "arch", nil
	case system == "Linux" && installed("apt-get"):
		return "debian", nil
	case system == "Linux":
		return "", errors.New("Unsupported Linux: needs pacman or apt-get. Preview another platform with --platform.")
	}
	return "", fmt.Errorf("Unsupported system: %s. Preview a platform with --platform mac|arch|debian.", system)
}

func checkPlatform(platform string) error {
	out, _ := exec.Command("uname", "-s").Output()
	system := strings.TrimSpace(string(out))
	switch platform + ":" + system {
	case "mac:Darwin":
	case "arch:Linux":
		if !installed("pacman") {
			return errors.New("Arch setup requires pacman.")
		}
	case "debian:Linux":
		if !installed("apt-get") {
			return errors.New("Debian/Ubuntu setup requires apt-get.")
		}
	default:
		return fmt.Errorf("Cannot apply %s setup on %s. Use --dry-run to preview it.", platform, system)
	}
	if os.Geteuid() == 0 {
		return errors.New("Run as your normal user; package tasks request sudo when needed.")
	}
	return nil
}
