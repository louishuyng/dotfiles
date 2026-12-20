# scripts

Standalone scripts. The `core` bootstrap task links this folder to
`~/.config/scripts`, and the shell configs put it on `PATH`, so each file runs by
name. See the [architecture guide](../docs/architecture.md#folder-map).

| Script | Does |
| --- | --- |
| `app` | Pick an app in `/Applications` with fzf and open it |
| `better_branch` | List Git branches with ahead/behind counts |
| `nanoleaf-sync` | Mirror the screen's dominant color to a Nanoleaf controller |
| `random-choice` | Pick one item at random (compiled binary) |
| `setup_git_ssh` | Point this repo at the `open_source` SSH key |
| `toggle-dock` | Show or hide the macOS Dock |
| `update-egm.sh` | Refresh the vendored Elephant-Goldfish Model in `ai/vendor/egm` |
| `update_sketchybar_icon.sh` | Rebuild the SketchyBar app font and icon map |

`tests/` holds this folder's own checks. Keep a script here only if it runs by
name; a script that one config calls belongs beside that config.
