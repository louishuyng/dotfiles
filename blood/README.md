# blood

Native helpers written in [Blood](https://blood-lang.org).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `dotbin/` | Status segments of tmux, the SketchyBar bar, and the commands bound to keys in tmux, Rex and Cursor, and the commands in `scripts/` and `raycast/` | `core`, `tmux`, `desktop`, `editors` |
| `barkit/` | What the bar needs Apple's frameworks for: sound outputs, menus, calendar, windows, notch and drawn images; and `WifiScan.app` | `desktop` |

| Command | Does |
| --- | --- |
| `dotbin projects` | Picks a project and opens it in tmux. `projects rex` and `projects cursor` do the same in those apps |
| `dotbin playzone [NAME]` | Opens a [playzone](../terminals/playzones/playzones.toml), or the picker |
| `dotbin rex focus`, `ui` | Brings Rex to the front on a terminal; sets its flat look |
| `dotbin note`, `appearance`, `tmux-theme` | Scratch note, macOS dark mode, tmux theme |
| `dotbin bar …` | The [SketchyBar](../desktop/sketchybar/README.md) bar: `bar start` builds it, the rest are its cells, popups, animations and watchers |
| `dotbin script NAME` | The commands in [scripts/](../scripts/README.md) and `raycast/`, picked by file name |
| `dotbin sysstat`, `agents` | Status segments |

Bootstrap installs the toolchain that `dotbin/package.blood` pins and builds
`~/.local/bin/dotbin`. To work on it, from `blood/dotbin` (fish):

```fish
fish_add_path ~/.blood/bin
blood check --all-errors
blood test
blood build dotbin.main -o /tmp/dotbin
```

`DOTBIN=/tmp/dotbin go -C tests/dotbin test .`, from the repo root, checks that build against
fake terminals and a fake bar. Why Blood, and what it costs: [ADR 0013](../docs/adr/0013-blood-for-helpers.md).

## barkit

`dotbin` runs `desktop/sketchybar/helper/barkit COMMAND`:

| Command | Does |
| --- | --- |
| `audio [set ID \| bt \| connect ADDRESS \| watch COMMAND]` | Lists and switches sound outputs; runs a command when mute or the output changes |
| `axmenu front \| menus PID \| settings PID \| press PID MENU ITEM` | The front app, and an app's menus through Accessibility |
| `events YYYY-MM-01 [IDS] \| today \| calid NAME` | Apple Calendar's events |
| `newwin EXCLUDED [INCLUDED]`, `clickaway COMMAND`, `mouse` | Says when a large window is new; runs a command on a click outside the bar; where the mouse is |
| `notch [DISPLAY]`, `displays` | The notch's edges; the UUIDs of the displays |
| `textpng`, `textspans`, `panel`, `artfit` | Text, the rows of a popup with buttons, and square album art as images |
| `appicon PATH.app`, `signal`, `load` | An app's icon as pixels for `dotbin` to engrave; the Wi-Fi signal in dBm; CPU ticks since boot |
| `chromejs PID URL-PART SCRIPT` | JavaScript in a tab of one Chrome |

Build it and the Wi-Fi app, from `blood/barkit`. `pkg fetch` gets Blood's `objc` package at the
commit in `package.lock`:

```sh
helper=../../desktop/sketchybar/helper
blood pkg fetch
blood check --all-errors barkit barkit.wifiscan
blood test
blood build barkit.main -o "$helper/barkit"
mkdir -p "$helper/WifiScan.app/Contents/MacOS"
cp "$helper/wifiscan.plist" "$helper/WifiScan.app/Contents/Info.plist"
blood build barkit.wifiscan.main -o "$helper/WifiScan.app/Contents/MacOS/WifiScan"
codesign --force --sign - "$helper/WifiScan.app"
```

Name both namespaces in `blood check`: a bare `blood check` also checks `objc`, which 0.0.22 refuses for
seven functions that barkit does not use. macOS ties the Location permission to the signature, so it may ask
again after a rebuild that changes `WifiScan.app`.
