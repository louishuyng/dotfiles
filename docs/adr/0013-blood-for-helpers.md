# Write native helpers in Blood

Proposed on 2026-12-24 for the dotfiles owner, who asked for Blood wherever it can
replace something, with Rust or Go as the other choices over shell, JavaScript,
TypeScript and Swift.

## Context

`dotbin`, the status helper that tmux and SketchyBar fork every few seconds, was
written in Rust, with shell copies of four commands as a fallback. Scripts and shell
configs called `jq`, `fd`, `rg --files` and `du`.

## Decision

- `dotbin` lives in `blood/dotbin`, pinned to one toolchain in `package.blood`. Its shell copies and
  the light theme's `cpu.sh` and `ram.sh` are gone.
- Configs call `bjq`, `bfd`, `bgrep --files` and `bdu`. Text search stays on ripgrep
  and scripts keep awk; the [measurements](../performance/blood-2026-12-24.md) say why.
- `dotbin` keeps calling `/usr/bin/curl` for usage APIs. Blood's own TLS has not been
  audited, and those requests carry OAuth tokens.
- Bootstrap stays in Bash. It runs before any compiler exists on a new machine.

## Trade-offs

- **Blood is pre-alpha.** Releases before 1.0 may break source, so an upgrade means
  changing the pin and running `blood test`. Rust would not have this cost, and ran at
  the same speed.
- **No fallback.** Without `dotbin`, tmux status segments stay empty. The `tmux` and
  `desktop` bootstrap tasks build it.
- **Debian has no packages for the tools.** Bootstrap links the original commands under
  the Blood names there.

## Update, 2026-12-24: the terminal scripts too

The owner asked for the shell scripts to go as well. The pickers, playzones and pane
commands of tmux, Herdr, Rex, the Herdr app and Cursor are subcommands of `dotbin`, which
shares one Herdr client and one project list between them. They run
[2.2 to 3.4 times as fast](../performance/scripts-2026-12-24.md).

- A playzone is now data in `playzones.toml`, not a script of its own.
- Without `dotbin` those keys do nothing, so `tmux`, `desktop` and `editors` all build it.
- Changing one of these commands now needs a build, where a script took effect on save.
- Fish and Zsh config and `bootstrap.sh` stay shell: the first two are read by a shell, and
  the last runs before a compiler exists.

## Update, 2026-12-24: the whole SketchyBar bar

The bar was 51 Bash files and a Python one. It is now `dotbin bar`, and SketchyBar runs that
binary on every event. Its commands run [1.1 to 5.2 times as fast](../performance/bar-2026-12-24.md).

- `dotbin` grew from 1.1 to 1.8 MB, since the bar, the pickers and the tmux segments share it.
- `config.sh` stays the one file to edit. It is parsed as `NAME=value` lines and never run.
- The Swift helpers stay. They call CoreAudio, EventKit, CoreWLAN and Accessibility, which Blood
  has no bindings for.
- Without `dotbin` there is no bar, where before a broken script lost one cell.

## Update, 2026-12-24: bootstrap in Go

The Bash engine and the TypeScript setup screen are now one Go program, `bootstrap/`. The
reason to stay in Bash was that no compiler exists on a new machine. `bootstrap.sh` answers
it: it is 40 lines that download a pinned Go, check its SHA-256 and build the program.

- Go, not Blood: one small archive brings compiler and linker on macOS and Linux, while Blood
  also needs Clang 16. Agent Hub needs Go anyway.
- The plan lists the same packages and links for every task on every platform. Inline
  `bash -c` steps became plain commands, so the plan shows exactly what runs.
- Bun is no longer needed to set up a machine.
- The first run on a new machine downloads about 70 MB and takes 20 seconds longer.
- A plan of all 24 tasks takes [205 ms instead of 465](../performance/setup-2026-12-24.md).
  `--list` takes 197 ms instead of 30, because every run first checks that the build is current.
- SketchyBar's helper, app font and app switcher builds moved in as subcommands.

`scripts/`, `raycast/` and `sketchybarrc` are now files of one `#!` line that starts
`dotbin script` with the file's own path, so no shell runs. Fish and Zsh config, `bootstrap.sh`,
vendored scripts and the short Helm and Docker installers under `devops/` stay shell.

## Update, 2026-12-24: Zsh and Herdr dropped

Neither was in daily use, so their configs, their bootstrap tasks and the `dotbin herdr`, `app` and
`issues` commands are gone.

- The bats and Python tests of `dotbin` are one Go module, [tests/dotbin](../../tests/dotbin).
- The installers under `devops/` were one to five commands each. They are now documented in
  [devops/README.md](../../devops/README.md) instead of wrapped in scripts.
- Fish config, `bootstrap.sh` and vendored scripts stay shell.

## Update, 2026-12-24: a language order for the whole repo

The owner set the order Blood, Rust, Go, Lua. The rule is in the
[architecture guide](../architecture.md#languages), and
[languages.go](../../tests/languages/languages.go) enforces it.

- Generated completions were three quarters of the shell code. Fish now asks the tools for them.
- Fish functions that ran other programs are `dotbin` commands. The 20 that shell history
  showed unused for a year or more are gone, as are Pi extensions of apps no longer installed.
- Go is for bootstrap and for code that is already Go. The owner chose Blood over Go for the
  rest, the Agent Hub server included, knowing that Blood is pre-alpha.
- The app switcher goes to Rust, because it subclasses AppKit views that Blood's Objective-C
  package does not aim at.
- Still to port: the Agent Hub pages, `nanoleaf-sync`, the Factory hook and the Fish greeting. The
  Agent Hub server has [its own decision](0015-agent-hub-server-in-blood.md).

## Update, 2026-12-24: no more Swift

SketchyBar's 13 Swift helpers are now [barkit](../../blood/README.md#barkit), one Blood program,
and `WifiScan.app`. The app switcher is Rust. Medians of 40 runs in milliseconds:

| Helper | Swift | Blood |
| --- | --- | --- |
| `notch` | 45.3 | 47.4 |
| `displays` | 31.4 | 33.4 |
| `audio` | 72.7 | 71.4 |
| `axmenu front` | 11.3 | 11.8 |
| `axmenu menus` | 57.4 | 60.6 |
| `events today` | 60.7 | 61.9 |
| `newwin` | 50.9 | 52.9 |
| `textpng` | 59.5 | 60.8 |

- This buys one language and one build, not speed: most of the time is Apple's frameworks loading.
- Blood's `objc` package is fetched from GitHub on the first build, at the commit in `package.lock`.
- The rebuilt `WifiScan.app` has a new signature, so macOS may ask for Location once more.
- Rust is needed only for the app switcher, which bootstrap builds on request.

## Update, 2026-12-24: the app switcher is Blood

The app switcher, now named Muỗi (`desktop/muoi/`), is Blood on [pkg/ui](https://blood-lang.org/),
so the repo has no Rust left.
pkg/ui draws the panel itself, so no AppKit view is subclassed. A few `objc` calls cover what
pkg/ui lacks: app icons, the mouse position and screen frames.

- The switcher stays running with its panel hidden, because starting the process is most of the cost
  of opening. The Karabiner shortcut runs `pkill -USR1 -x Muoi || open -a …`: the signal shows
  or hides the panel, and the first use after login starts the process.
- The panel appears without a fade. macOS often held the window's alpha changes back for half a
  second, mostly with Raycast open: 24 opens with the fade took 206 to 1166 ms to become opaque, and
  24 without it took 106 to 186 ms.
- pkg/ui gives the app no reopen event, so `open -a` does nothing while the switcher is running.
- The app folders are read after the panel is shown, so a newly installed app appears just after the panel does.
- The binary is 2.1 MB, up from 0.45 MB.
- ⌘, opens settings that change the shortcuts, saved in the app's defaults under `keys`. A custom
  shortcut that opens the switcher is registered by the app itself, so it works only while the
  switcher runs. Both ⌘ keys stay in Karabiner and start the switcher after login.
- pkg/ui forces a Dock icon, so the switcher subclasses `NSApplication` to ignore that call.
- While open it selects a Latin keyboard layout, then restores the previous one: Telex held letters
  back from the search.
- Not ported: the ⌘, theme picker and its 14 themes, the most-recently-used order and wheel
  scrolling. ⌘K (pin, uninstall) and the saved pins work as before.
