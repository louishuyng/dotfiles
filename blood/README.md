# blood

Native helpers written in [Blood](https://blood-lang.org).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `dotbin/` | Status helpers that tmux and SketchyBar fork every few seconds | `tmux`, `desktop` |

Bootstrap installs the toolchain that `dotbin/package.blood` pins and builds
`~/.local/bin/dotbin`. To work on it, from `blood/dotbin` (fish):

```fish
fish_add_path ~/.blood/bin
blood check --all-errors
blood test
blood build dotbin.main -o /tmp/dotbin
```

`DOTBIN=/tmp/dotbin bats tests/tmux` checks that build against fake tmux panes. Why
Blood, and what it costs: [ADR 0013](../docs/adr/0013-blood-for-helpers.md).
