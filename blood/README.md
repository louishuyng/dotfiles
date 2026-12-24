# blood

Native helpers written in [Blood](https://blood-lang.org).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `dotbin/` | Status segments of tmux, the SketchyBar bar, and the commands bound to keys in tmux, Rex and Cursor, and the commands in `scripts/` and `raycast/` | `core`, `tmux`, `desktop`, `editors` |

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
