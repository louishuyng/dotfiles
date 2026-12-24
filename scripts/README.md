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
| `toggle-dock` | Show or hide the macOS Dock |

`app`, `better_branch` and `toggle-dock` are one line that starts
[`dotbin script`](../blood/README.md), as are the files in `raycast/`. Their code is
`blood/dotbin/scripts.blood`, which picks the command by file name. To add one, add a file
with the same line and a row in `script_main`.

Two jobs need no script:

```fish
git -C ~/.dotfiles config core.sshCommand 'ssh -i ~/.ssh/open_source' # push this repo with its own key
agent-hub -root ~/.dotfiles vendor update egm # refresh ai/vendor/egm
```

Keep a script here only if it runs by name; a script that one config calls belongs
beside that config.
