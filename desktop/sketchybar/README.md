# SketchyBar Island with Spaceman

![Left end: workspace, front app, music and volume](../../docs/images/bar-left.png)

![Right end: Docker and local servers; agents and plan usage; the machine, battery, Tailscale and Wi-Fi; the date](../../docs/images/bar-right.png)

[sketchybarrc](sketchybarrc) runs `dotbin bar start`. The bar is written in [Blood](../../blood/README.md), in [`blood/dotbin/bar*.blood`](../../blood/dotbin/bar.blood): cells, popups and watchers are `dotbin bar` subcommands. What needs a macOS framework (audio, calendar, Accessibility, drawing) is a `barkit` subcommand, from [`blood/barkit`](../../blood/barkit/main.blood); it is built into [helper/](helper), beside `WifiScan.app`, which holds the Location permission for Wi-Fi names.

This is an adaptation of [garamnohhh/sketchybar-island](https://github.com/garamnohhh/sketchybar-island/tree/26b80f66fb7ac1cfc940cc7eebc8e41c06c3797b), used under its [MIT license](LICENSE). It replaced the earlier Lua bar (removed 2026-11-29, still in the Git history) with notch-aligned islands, media controls, agent usage and popups. The upstream documentation is in [README.upstream.md](README.upstream.md).

## Setup

Keep `~/.config/sketchybar` symlinked to this directory. Install the dependencies and build the helpers from the repo root:

```sh
brew install media-control coreutils
brew install --cask font-sf-mono-nerd-font-ligaturized font-jetbrains-mono-nerd-font
bash bootstrap/bootstrap.sh helpers
sketchybar --reload
```

SketchyBar, Spaceman, `~/.local/bin/dotbin` and Xcode Command Line Tools must already be installed; the `desktop` [bootstrap task](../../bootstrap/README.md) does all of it. Compiled helpers are ignored by Git and must be rebuilt on a new Mac. `bash bootstrap/bootstrap.sh icons` builds an app font and icon map that the bar no longer uses: `barkit appicon` draws the front app's own icon. Do not run the upstream installer: it replaces the dotfiles symlink.

Edit [config.sh](config.sh) for appearance and personal settings. It is read as plain `NAME=value` lines, not run, so shell code in it has no effect. The theme follows macOS appearance; Rectangle auto-maximize is disabled because Spaceman manages windows. The ports popup searches processes under the home directory.

The leftmost title shows the focused Spaceman workspace, mapped from its letter to a name in [bar_left.blood](../../blood/dotbin/bar_left.blood), followed by a slash and the front app. Spaceman has no workspace-change hook, so `dotbin bar watch-spaces` follows its agent log and sends `spaceman_workspace_change` on every completed switch, with a 30-second polling fallback. Failed or stalled Spaceman calls leave the last good display intact. Workspace and front-app names share a layout lock; a new name and everything that moves with it go to SketchyBar in one command.

Apple Music is shown by its friendly name even when Spotlight cannot resolve the app's bundle identifier.

## Icons and levels

`dotbin` draws every icon after Vercel's [Geist icons](https://vercel.com/geist/icons), with lines of 1 point, as thin as the text, and edges on whole pixels of a Retina screen. All share one ink, and only what an icon measures has a colour, like the lamps of a machine. `PALETTE` in [config.sh](config.sh) picks those colours; gold for watch and red for act are the same in every palette. [bar_palette.blood](../../blood/dotbin/bar_palette.blood) holds them.

Nothing on the bar moves. A cell sends SketchyBar a picture only when what it shows has changed, and the pictures are kept in `~/.cache/sketchybar/icons`. On the right are four groups with a thin rule between them: what runs here, the agents, the machine and its network, and the clock. `FLAT_ORDER` in [bar_items_right.blood](../../blood/dotbin/bar_items_right.blood) holds their order. [ADR 0018](../../docs/adr/0018-still-geist-bar-icons.md) explains why, and what it saves.

`LOGO` names a picture in [assets/logo](assets/logo), drawn at half its size. `jet` is another artist's work, so Git ignores it; a Mac without the file shows the dolphin.

An icon has three levels: fine, watch (gold, with a triangle) and act (red, with a disc). CPU, GPU, battery and Wi-Fi must come back 5 past the threshold before their level drops.

| Icon | Shows | Watch | Act |
| --- | --- | --- | --- |
| Chip | Memory as the fill of its core | CPU 70 % or GPU 90 % for 15 s, or memory pressure "warning" | CPU 90 % for 15 s, or "critical" |
| Battery | The charge; a bolt while charging | 20 % on battery | 10 % on battery |
| Claude, Codex, Grok | Usage of the plan | 80 %, or 50 % and ahead of the clock | 95 % |
| Terminal | Agents in Rex: a green prompt while one works, dim while none does | Stalled | Waiting for you |
| Box | Running Docker containers; no number when none runs | Starting or restarting | Unhealthy |
| Wi-Fi | The signal; the name is in the popup | -68 dBm | -76 dBm, or no network |
| Ring | How much of the day has run: a tick for every two hours | | |

CPU, GPU and memory are the numbers of Activity Monitor: the busy share of all cores since the last reading, the driver's "Device Utilization", and Memory Used without cached files. The popup also shows the swap in use.

When Apple Music hangs on "AutoPlay", the bar shows what plays behind it. Its button then pauses Apple Music first, because macOS sends media commands only to the player it names.

The servers have lamps while a local one listens, and Tailscale's mark is lit while it is connected. The disc is lit while music plays.

## Popups with buttons

A framed word in a popup is a button, and so are ▶ and ■. Whatever deletes something or ends a process asks first, in the popup.

| Popup | Buttons |
| --- | --- |
| Docker | ▶ and ■ start and stop a container or a whole Compose project. A click on a name opens its image and ports, with `restart`, `logs`, `shell`, the port in the browser, and `remove` for a stopped one. Stopping a `--rm` container deletes it, so that asks. With OrbStack off, `start` starts it |
| Ports | `open` shows the port in the browser. `kill` asks the process to end, and `stop` stops the container behind a port |
| System | `clean` opens a new OpenCode desktop session on the dotfiles project with a prompt that asks for the [clean-disk](../../ai/skills/clean-disk/SKILL.md) skill. OpenCode asks to open the project first; the prompt is only filled in, and Return sends it |
| Tailscale | `turn on` and `turn off` run `tailscale up` and `down` |
| Logo | `new` opens a new OpenCode desktop session on the dotfiles project. `awake` keeps the Mac on, `looks` flips dark mode, and `palette` and `logo` write the choice to [config.sh](config.sh) and reload the bar |
| Logo, Git | The repositories open in Rex, with their branch and changes. A click on one shows its pull requests and worktrees, with `lazygit` and `GitHub` |
| Workspace name | The apps on each workspace. A click on a name goes there, and `move here` sends the front window there |
| Terminal | `go` shows the agent in Rex. `answer` shows the end of a waiting agent's screen, with Return and Esc as buttons. The key is sent only while that screen is unchanged. `interrupt all` sends Esc to every working agent |
| Wi-Fi | The speed of the network, the three busiest apps, how fast the router, the internet and the name server answer, and `join` for the saved networks in range. It measures only while it is open |
| Clock | `25 min` and `50 min` start a focus session. The bar counts it down in place of the date, and a notification ends it. It does not silence other notifications: macOS has no command for that |

`lazydocker`, logs, shells and the config editor open in `TERMINAL_APP`: in Rex as windows of a session named `bar`, else in Ghostty. SketchyBar only tells which row was clicked, so each row is one picture and [bar_panel.blood](../../blood/dotbin/bar_panel.blood) finds the button from where the mouse is.

## Agents and Claude usage

The terminal shows live coding agents running in Rex. `dotbin bar watch-rex` follows `rex events` and fires `agent_status_change` when an agent starts, ends, or changes status; `dotbin bar pilo` then lists them. A working agent shows as running, an approval prompt as waiting, and an ended turn as idle; an agent still working with no status change for 10 minutes shows as stalled. A 30-second poll is the backstop. Agents outside Rex, such as one in plain tmux, do not appear. `go` focuses that agent's terminal in Rex. Set `PILO_ISLAND=0` in `config.sh` to hide the terminal.

The agent cell shows Claude and Codex 5-hour usage, plus the Grok weekly pool from the newest Grok Bot local reading (`percentUsed` / `nextResetMs`). A missing or past-reset reading shows —; the bar does not call xAI. The Claude usage cell reads the newest available local source: Claude Code's `/usage` cache, Claude desktop history, or reports written by Pilo's bundled `pilo-usage` plugin. The Fish configuration enables the plugin for new Claude sessions after Pilo has started. Restart Claude from a new Fish shell to load it; the first measurement writes a report after a turn. Alternatively, run `/usage` in Claude Code to populate its cache. While no source exists, the popup says `claude · run /usage`; a missing reading is not a measurement of zero usage. No account credentials are read by the bar.

The front-app menu requires Accessibility permission for SketchyBar. Nearby Wi-Fi scanning requires Location permission for SketchyBar Wi-Fi Scan; calendar events require Calendar access. Grant these in macOS when prompted if you want those features. The calendar grid works without calendar-event access.

## Change it

Rebuild `dotbin` ([how](../../blood/README.md)), then run `sketchybar --reload`. `NAME=wifi SENDER=forced dotbin bar wifi` runs one cell by hand. The bar keeps its state, pictures and `health.log` in `~/.cache/sketchybar`.
