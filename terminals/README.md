# terminals

Terminal emulators, multiplexers, and the tools that manage sessions and panes.
Placement rules and link targets are in the
[architecture guide](../docs/architecture.md#folder-map).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `ghostty/` | Ghostty, the primary terminal | `ghostty` |
| `alacritty/` | Alacritty config | `alacritty` |
| `tmux/` | `.tmux.conf`, status scripts, light and dark plugins | `tmux` |
| `sesh/` | tmux session picker and its roots | `tmux` |
| `herdr/` | Herdr multiplexer config and scripts. Keymap: [herdr/README.md](herdr/README.md) | `tmux` |
| `herdr-app/` | Herdr desktop app: mods, themes, layouts, keys | `tmux` |
| `herdr-projects/` | Herdr project settings. See [herdr-projects/README.md](herdr-projects/README.md) | `tmux` |
| `rex/` | Rex terminal config and scripts | `tmux` |
| `sofka/` | Sofka config | `tmux` |
| `playzones/` | Layout presets opened from tmux, Herdr, and Rex | none: called by path |
| `notes/` | The scratch-note popup bound to `C-a n` | none: called by path |
| `tuicr/` | Terminal code-review tool | `cli` |
| `neofetch/` | Neofetch config | `cli` |

tmux, Herdr, and Rex call scripts here by absolute path
(`~/.dotfiles/terminals/...`). Checks for them live in [tests/](../tests/README.md).
