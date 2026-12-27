# scripts

Standalone scripts. The `core` bootstrap task links this folder to
`~/.config/scripts`, and the shell configs put it on `PATH`, so each file runs by
name. See the [architecture guide](../docs/architecture.md#folder-map).

| Script | Does |
| --- | --- |
| `app` | Pick an app in `/Applications` with fzf and open it |
| `better_branch` | List Git branches with ahead/behind counts |
| `ghx doctor`, `ghx gh pr …`, `ghx git push`, `ghx approve URL...` | [Select the GitHub account](../docs/adr/0017-github-account-routing.md) by origin or by each PR URL |
| `gbre [TICKET]`, `gcre` | Start a REG ticket branch; commit with the ticket from the branch name |
| `gccp` | Cherry-pick a ticket's tags onto a release branch and open the pull request |
| `gcprev`, `gcnext` | Step HEAD back and forth along a branch |
| `kill-port PORT` | Stop what listens on a TCP port |
| `nanoleaf-sync` | Mirror the screen's dominant color to a Nanoleaf controller |
| `p-clean` | Kill editors, agents and language servers, and stop PostgreSQL |
| `random-choice` | Pick one item at random (compiled binary) |
| `toggle-dock` | Show or hide the macOS Dock |

All but `nanoleaf-sync` and `random-choice` are one line that starts
[`dotbin script`](../blood/README.md), as are the files in `raycast/`.
`blood/dotbin/scripts.blood` picks the command by file name; the Git commands are in
`git.blood`. To add one, add a file
with the same line and a row in `script_main`.

Two jobs need no script:

```fish
git -C ~/.dotfiles config core.sshCommand 'ssh -i ~/.ssh/open_source' # push this repo with its own key
agent-hub -root ~/.dotfiles vendor update egm # refresh ai/vendor/egm
```

Keep a script here only if it runs by name; a script that one config calls belongs
beside that config.
