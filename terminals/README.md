# terminals

Terminal emulators, multiplexers, and the tools that manage sessions and panes.
Placement rules and link targets are in the
[architecture guide](../docs/architecture.md#folder-map).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `ghostty/` | Ghostty, the primary terminal | `ghostty` |
| `alacritty/` | Alacritty config | `alacritty` |
| `tmux/` | `.tmux.conf`, light and dark plugins | `tmux` |
| `sesh/` | tmux session picker and its roots | `tmux` |
| `rex/` | Rex terminal config and the Lua it runs | `tmux` |
| `sofka/` | Sofka config | `tmux` |
| `playzones/` | Layout presets opened from tmux and Rex | none: read by `dotbin` |
| `notes/` | The scratch-note popup bound to `C-a n` | none: read by `dotbin` |
| `tuicr/` | Terminal code-review tool | `cli` |
| `neofetch/` | Neofetch config | `cli` |

Keys in tmux and Rex run `~/.local/bin/dotbin`, whose commands are listed in
[blood/](../blood/README.md). Checks for them live in [tests/](../tests/README.md).
