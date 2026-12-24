# Dotfiles / terminal to desktop

My daily development setup: Neovim, Fish, and a tiled macOS desktop. One script
rebuilds it on a new machine.

[![Neovim beside a new Fish terminal in Ghostty, under SketchyBar](docs/images/desktop.png)](docs/showcases.md)

[More showcases →](docs/showcases.md)

## The setup

| Terminal & coding                       | macOS desktop                               |
| --------------------------------------- | ------------------------------------------- |
| [Neovim](nvim) · editor                 | [Spaceman](desktop/spaceman) · windows      |
| [Fish](shell/fish) · shell              | [SketchyBar](desktop/sketchybar) · menu bar |
| [Ghostty](terminals/ghostty) · terminal | [Karabiner](desktop/karabiner) · keybindings |
| [Tmux](terminals/tmux) · sessions       | [Raycast](raycast) · launcher scripts       |

## Layout

Folders group configs by what the tool is for. Each folder's README lists what it
holds and which bootstrap task links it.

| Folder | Holds |
| --- | --- |
| [`nvim/`](nvim) | Neovim config ([layout](docs/nvim-structure.md)) |
| [`shell/`](shell/README.md) | Fish, Nushell, Starship, Atuin, mise |
| [`terminals/`](terminals/README.md) | Ghostty, Alacritty, tmux, Rex, sesh |
| [`editors/`](editors/README.md) | Doom Emacs, Zed, Cursor, IdeaVim |
| [`desktop/`](desktop/README.md) | Spaceman, SketchyBar, Karabiner, wallpapers |
| [`tools/`](tools/README.md) | Git, gh-dash, Yazi, k9s, Superfile |
| [`ai/`](ai/README.md) | Agent instructions, skills, hooks, OpenCode, Pi |
| [`blood/`](blood/README.md) | `dotbin`, the commands behind tmux, Rex and SketchyBar |
| [`scripts/`](scripts/README.md) | Standalone scripts on `PATH` |
| [`devops/`](devops/README.md) | Docker Compose and Helm values for local services |
| [`bootstrap/`](bootstrap/README.md) | The installer and its checks |
| [`tests/`](tests/README.md) | Checks for the configs above |
| [`docs/`](docs/README.md) | Architecture guide, decisions, key bindings |

The [architecture guide](docs/architecture.md) shows where each folder is linked
on the machine and where a new config goes.

## Blood, before and after

The status helper and several command-line tools run on
[Blood](https://blood-lang.org), a young systems language.

[![Run time per command before and after Blood: folder size drops from 752 to 203 ms, the tmux memory segment from 54 to 25 ms, and most others change by less than 5 ms](docs/images/blood-benchmark.svg)](docs/performance/blood-2026-12-24.md)

[How it was measured, and why ripgrep and awk stay →](docs/performance/blood-2026-12-24.md)

The pickers of tmux and Rex were Bash scripts. They are now part
of `dotbin`.

[![Run time per command before and after replacing shell scripts: the project list drops from 125 to 57 ms](docs/images/scripts-benchmark.svg)](docs/performance/scripts-2026-12-24.md)

So is the SketchyBar bar, which was 51 Bash files.

[![Run time per SketchyBar command, Bash against Blood: an app switch drops from 120 to 44 ms, the battery popup from 192 to 109 ms, drawing all pictures from 155 to 30 ms](docs/images/bar-benchmark.svg)](docs/performance/bar-2026-12-24.md)

The branch list moved there too, and the [installer](bootstrap/README.md) is now a Go
program. Its task list got slower, because each run first checks that the build is current.

[![Run time before and after: the branch list drops from 884 to 37 ms, the setup plan from 465 to 205 ms, and the setup task list rises from 30 to 197 ms](docs/images/setup-benchmark.svg)](docs/performance/setup-2026-12-24.md)

## Agent Hub, Node to Go

[Agent Hub](ai/agent-hub/README.md), the local dashboard for coding agents, runs on a
server in Blood. The step from Node to Go brought the gains below. The step from Go to Blood halved
the wait for shared setup data and left reports as fast as they were.

[![Agent Hub as a login service, Node against Go: a 7-day usage report drops from 1,722 to 313 ms, the first index of 2 GB of history from 33 to 4 seconds, and memory from 884 to 220 MiB](docs/images/agent-hub-benchmark.svg)](docs/performance/agent-hub-2026-12-24.md)

[How it was measured →](docs/performance/agent-hub-2026-12-24.md)

## Set up

Configs retain personal paths and Git identity. Review them before applying.
From the repo root, run one script on macOS, Arch, or Debian/Ubuntu. It opens a
setup screen: select tasks, review commands, then apply.

```bash
bash bootstrap/bootstrap.sh
```

Preview without changing files:

```bash
bash bootstrap/bootstrap.sh --tasks core,git,fish,nvim,tmux,ghostty,fonts --dry-run
```

See the [bootstrap guide](bootstrap/README.md) for options, backups, platform
limits, and manual steps.

## Extend

1. Put the config in the folder the
   [placement table](docs/architecture.md#where-a-new-config-goes) names.
2. Add its task to `bootstrap/tasks.go`, following
   [Maintain the bootstrap](bootstrap/README.md#maintain-the-bootstrap).
3. Run the [checks](docs/architecture.md#checks).
