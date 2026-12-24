# blood

Native helpers written in [Blood](https://blood-lang.org).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `dotbin/` | Status segments of tmux, the SketchyBar bar, and the commands bound to keys in tmux, Herdr, Rex and Cursor, and the commands in `scripts/` and `raycast/` | `core`, `tmux`, `desktop`, `editors` |

| Command | Does |
| --- | --- |
| `dotbin projects` | Picks a project and opens it in tmux or Herdr. `projects rex` and `projects cursor` do the same in those apps |
| `dotbin playzone [NAME]` | Opens a [playzone](../terminals/playzones/playzones.toml), or the picker |
| `dotbin herdr tab-move`, `pane-swap`, `board` | Herdr actions its own CLI lacks |
| `dotbin app split`, `resize` | tmux-like panes in the Herdr app |
| `dotbin rex focus`, `ui` | Brings Rex to the front on a terminal; sets its flat look |
| `dotbin issues` | Open pull requests and the Jira sprint as JSON, for the Herdr app |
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

`DOTBIN=/tmp/dotbin bats tests/tmux tests/herdr tests/scripts` checks that build against fake terminals,
and `DOTBIN=/tmp/dotbin python3 -m unittest discover -s tests/sketchybar` against a fake bar. Why
Blood, and what it costs: [ADR 0013](../docs/adr/0013-blood-for-helpers.md).
