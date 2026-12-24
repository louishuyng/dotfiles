# Set up dotfiles with a reviewed plan

Run one script on macOS, Arch, or Debian/Ubuntu. It detects the platform and
opens a setup screen: select tasks, review their commands, then apply. This guide
is for the dotfiles owner; the configs retain personal paths and Git identity.

```bash
bash bootstrap/bootstrap.sh
```

| Step | Keys |
| --- | --- |
| 1 Select | `↑`/`↓` move, `space` toggle, `a` all, `l` links only, `b` back up conflicts, `enter` review |
| 2 Review | Shows the dry run. `enter` apply, `b` toggle backup, `esc` back |
| 3 Apply | Shows each task's status and the live log. `ctrl+c` stops; `q` quits when done |

The first five tasks start selected. Nothing changes before Apply. When existing
configs are in the way, Apply stays locked until you turn on backup. Before
installing packages, the screen asks for your password once on the plain
terminal, because package output is piped into the log afterwards.

The installer is one Go program; the screen uses
[Bubble Tea](https://github.com/charmbracelet/bubbletea). `bootstrap.sh` builds it with
the Go on your `PATH`. A machine without Go gets a private copy, checked against its
SHA-256, in `~/.cache/dotfiles-bootstrap`; that download and the first build take about
20 seconds. On a dumb terminal the program uses numbered prompts, and `--plain` chooses
them directly.

## Preview before applying

```bash
bash bootstrap/bootstrap.sh --list
bash bootstrap/bootstrap.sh --tasks core,git,fish,nvim,tmux,ghostty,fonts --dry-run
bash bootstrap/bootstrap.sh --tasks core,git,fish,nvim,tmux,ghostty,fonts --backup
```

`--dry-run` prints the commands and existing config conflicts without changing
configs, installing software, or invoking package managers. Only the installer itself
is built, in `~/.cache/dotfiles-bootstrap`. You can preview any
platform from any host with `--platform mac|arch|debian`. Application checks the host platform and refuses root.
Tasks run once in their declared order; duplicate IDs are ignored.

| Option | Behavior |
| --- | --- |
| `--tasks ID,ID` | Choose explicit tasks; use `--list` to see platform availability |
| `--links-only` | Skip package and plugin installation; Nushell still generates its required init files from installed tools |
| `--backup` | Move conflicting configs into a private dated backup before linking |
| `--yes` | Apply explicit tasks without confirmation; backup permission remains separate |
| `--plain` | Use numbered prompts instead of the setup screen |
| `--platform ID` | Use `mac`, `arch`, or `debian` instead of the detected system |

`--tasks`, `--list`, `--dry-run`, `--yes`, and `--plain` skip the setup screen.
`--links-only` and `--backup` alone open it with that option already on.

To link installed applications without downloading packages:

```bash
bash bootstrap/bootstrap.sh --tasks fish,nvim,tmux,ghostty,ai --links-only --dry-run
bash bootstrap/bootstrap.sh --tasks fish,nvim,tmux,ghostty,ai --links-only --backup
```

Full package tasks require an internet connection and may request administrator
access. Homebrew uses its [official installer](https://docs.brew.sh/Installation)
when absent. Debian updates apt metadata; Arch uses `pacman -S --needed` and
assumes an already updated system. No task performs a blanket system upgrade or
adds an unsigned apt repository. Package managers retain their own prompts even
with `--yes`.

## Configuration and recovery

The installer resolves its checkout location, then ensures `~/.dotfiles` points
there because shell and editor configs reference that path. Config destinations
honor `XDG_CONFIG_HOME` except applications with macOS-specific locations. Correct
links are skipped. Conflicting files, directories, and dangling links require
`--backup` or an interactive backup confirmation before any task runs.

Backups live under
`${XDG_STATE_HOME:-~/.local/state}/dotfiles-bootstrap/backups/<date>-<pid>/`.
The final output prints the exact directory. Each backup retains its destination
path relative to the home; destinations outside the home retain their full path
inside the backup directory. A failed link replacement restores its previous
config. Earlier successful tasks remain applied if a later command fails.

To restore a config, first verify the destination is the installer-created
symlink, unlink it, and move its saved backup back to that destination. For
example, substitute the printed backup date in these commands:

```bash
readlink ~/.config/fish
unlink ~/.config/fish
bootstrap_backup="$HOME/.local/state/dotfiles-bootstrap/backups/<date>-<pid>"
mv "$bootstrap_backup/.config/fish" ~/.config/fish
```

Package installation, preferences, and generated plugin files have separate
lifecycles; restoring a config backup does not uninstall packages or revert
preferences. The opt-in `macos` task prints every preference write in the plan.
Changes to Finder, Spaces, and keyboard preferences may require a new login.

### OMP configuration

The `ai` task links OMP configuration on all three platforms without installing
OMP. Install the binary separately, then apply the links:

```bash
bash bootstrap/bootstrap.sh --tasks ai --links-only --dry-run
bash bootstrap/bootstrap.sh --tasks ai --links-only --backup --yes
```

The same script runs on Linux. Existing files are backed up, not merged;
review local preferences before applying.

| Dotfiles source | Installed path |
| --- | --- |
| `ai/config/native-omp.yml` | `~/.omp/agent/config.yml` |
| `ai/config/native-omp-keybindings.yml` | `~/.omp/agent/keybindings.yml` |
| `ai/config/native-omp-mcp.json` | `~/.omp/agent/mcp.json` |
| `ai/AGENTS.md` | `~/.omp/agent/AGENTS.md` |
| `ai/skills` | `~/.omp/agent/skills` |

An existing `~/.local/share/agent-hub/skills/omp` skills link stays managed by
Agent Hub. Session auto-naming lives under `title` in `native-omp.yml`; terminal
project names remain in `terminals/sesh/sesh.toml`.

Global reasoning and timing defaults live in `ai/config/native-omp.yml`. The config selects medium reasoning and enables
turn duration, token usage, and generation speed. Start a fresh agent session to use the
defaults; resumed sessions can retain their earlier reasoning level. Use
`omp --thinking high` for a standalone task that needs deeper reasoning.

Only configuration files are linked. Sessions, databases, caches, credentials,
and other runtime state remain under OMP's local directories. Do not put tokens
or private MCP headers in tracked configuration. The extension path retains this
owner's absolute home path; change it when installing for another user.

## Finish selected applications

1. Open a new terminal and run `fish`. The installer leaves your login shell
   unchanged. Add Fish to `/etc/shells` and use `chsh` yourself if desired.
2. Run `gh auth login`, then `gh extension install dlvhdr/gh-dash` if the setup
   reported missing authentication. SSH keys and SSH config stay under your
   control. The `git` task links the repo's personal identity and host settings.
3. Start Neovim to let its native `vim.pack` configuration install plugins. The
   config requires Neovim 0.12+. Debian uses
   [mise](https://mise.jdx.dev/getting-started.html) to install and select
   `neovim@latest` globally because [Debian 13's package](https://packages.debian.org/trixie/neovim)
   is older. Use an activated mise shell afterward. The `runtimes` task links
   the global tool versions from `shell/mise/config.toml`; run `mise install`
   to fetch them. `mise use --global node@24` edits that file through the link.
4. In Tmux, press prefix + I to install TPM plugins. Install Doom Emacs through
   its [upstream instructions](https://github.com/doomemacs/doomemacs#install),
   then run `doom sync` for the linked `.doom.d`. Herdr is config-only; its binary
   and optional popup applications require separate installation.
5. For `desktop`, grant Spaceman accessibility permission, then start Spaceman
   and `brew services start sketchybar` yourself. The task builds SketchyBar's
   Swift helpers (again by itself: `bash bootstrap/bootstrap.sh helpers`; needs Xcode
   Command Line Tools)
   and the `dotbin` status helper, with the [Blood](https://blood-lang.org)
   toolchain it installs in `~/.blood`, and installs the SketchyBar app font.
   Karabiner and OrbStack need their own first-launch permissions. A cask whose
   app you already installed by hand (OrbStack, Cursor, Zed, GoTiengViet) is
   skipped. The AI task links configuration;
   install those applications separately.

### Steps the script cannot do

The script installs software and links configuration. These need you:

1. Before cloning on a new Mac, run `xcode-select --install`. Git and the Swift
   compiler for the SketchyBar helpers come from it.
2. Sign in to 1Password first; it holds the credentials for the steps below.
3. Copy files that are kept out of the repository on purpose: SSH keys and
   `~/.ssh/config`, `~/.claude/settings.json`, `~/.codex/config.toml`, and the
   Fish credential and token files that `shell/fish` reads.
4. Sign in to each agent: `claude`, `codex`, `opencode`, `pi`, and `gh auth login`.
   The `ai` task installs Claude Code, Codex, OpenCode and rtk on macOS; the
   `runtimes` task installs Pi, ccstatusline and Portless as global npm tools
   through `shell/mise/default-npm-packages`. Install Grok, OMP and the
   Laravel CLI from their own installers if you use them.
5. Install Berkeley Mono by hand: copy the four `BerkeleyMono-*.ttf` files to
   `~/Library/Fonts`. Zed and Herdr use it, it is a paid font, and Homebrew has
   no cask for it.
6. In Raycast, import your exported settings (Settings > Advanced > Export) or
   turn on cloud sync. Hotkeys and extensions are not in this repository.
7. Turn on "launch at login" in each menu-bar app, and set the default browser.
8. Install App Store apps (Xcode, Outlook, Excel, WhatsApp, Kindle) and the
   private work tools yourself.

## Platform limits and retired commands

Arch gets every task except the macOS desktop ones (`desktop`, `karabiner`,
`apps`, `extras`, `macos`, `agent_hub`): Spaceman, SketchyBar, Karabiner and
Raycast have no Linux build. Arch packages come from the official repositories
when they exist there. The rest come from the AUR through `yay`, which the
script installs from `yay-bin` when it is missing: `sesh-bin`, `sofka`,
`urlview`, `herdr-bin`, `claude-code`, `openai-codex-bin`, `rtk-bin`, `crit`,
`tuxedo-bin`, `acli-bin`, `carapace-bin`, `tfenv`, `terraform-ls`, `kubeswitch`,
`cursor-bin`, `bgrep-bin`, `bfd-bin`, `bjq-bin` and `bdu-bin`. AUR
packages are user-maintained; read a PKGBUILD you do not
trust before you accept it. `pacman` and `yay` ask their own questions (package
providers, confirmation) even with `--yes`.

Debian tasks target Debian 13+ or Ubuntu 25.04+ package availability (including
Starship and git-delta). Its smaller task list avoids new apt repositories. Debian `fish` omits Atuin installation; the shell skips absent
optional tools. Shell, tmux, terminal, and Git configs still contain macOS paths
or commands such as `pbcopy`; the installer does not make those workflows portable.
Debian tmux session switching requires a separately installed `sesh`. The Blood tools
have no Debian package, so the `core` and `tmux` tasks link `rg`, `fdfind`, `jq` and
`du` as `bgrep`, `bfd`, `bjq` and `bdu` in `~/.local/bin`. Building `dotbin` needs
Clang 16 or later.

The Nushell task installs its command dependencies and generates Atuin/Zoxide
init files. Its environment retains legacy asdf paths; language-manager migration
is outside this bootstrap change. Mailspring's old theme replacement, BeEF's
vendored installer, source-built Lua LSP, old Packer/asdf setup, Yabai's scripting
addition, automatic services, hostname changes, and Spotlight disabling are
retired from automatic bootstrap. Install ZAP from its
[upstream downloads](https://www.zaproxy.org/download/); its
[Homebrew cask is disabled](https://formulae.brew.sh/cask/zap).

## Verify the installer

```bash
(cd bootstrap && go vet . && go test .)
```

Each check runs the real program in a temporary home, with stand-ins for package
managers, downloads, and desktop effects. They cover every platform's task previews, invalid input,
host guards, conflicts, backups, reruns, failed links, failed packages, and the
Neovim version gate. OMP coverage checks backup permission, preservation of local
settings and runtime state, Agent Hub skills links, fresh skills links, and
idempotent reruns on all three platforms.
The screen checks press keys against a fake job: the arguments it passes, the conflict
lock, scrolling, and the failed-task report.
A live fresh-machine install is a separate check.

## Maintain the bootstrap

Bootstrap must be able to rebuild this machine from a fresh checkout. Change it
in the same commit as the config it installs.

| File | Role |
| --- | --- |
| `bootstrap.sh` | Entry point: finds or downloads Go, then builds and starts the program |
| `main.go`, `prompt.go`, `plan.go` | Options, numbered prompts, and the review and apply steps |
| `tasks.go`, `tasks_*.go` | The task list, and one function per task |
| `install.go`, `engine.go`, `host.go` | Package managers and upstream installers; running commands, links, backups |
| `builds.go` | `helpers`, `icons` and `appswitcher`: Swift programs and the bar's app font |
| `screen.go`, `view.go`, `job.go` | Setup screen: keys and state, drawing, and the program run again as a job |
| `*_test.go` | Checks; `fakes_test.go` holds the stand-in commands |

When you add a config directory or a tool:

1. Add a row to `allTasks` in `tasks.go`, with the platforms that support it. The setup
   screen and `--list` pick it up.
2. Write its function in the `tasks_*.go` file of its domain. Install with `packages`,
   `aur` or `casks`; link with `linkConfig` or `linkHome`. Do anything else through `run`,
   and skip it when `linksOnly` is set, so `--links-only` and `--dry-run` hold. After a
   step fails the next ones do nothing, so a task needs no error handling.
3. Run the checks above. They preview every task on every platform.

When you remove or rename a config directory, remove or update its task, its
links, and any mention in this guide. When you change an output line that the screen
reads (`[N/M] task`, `[OK] task complete`, `Conflicts: N`), update `screen.go` and its test.
