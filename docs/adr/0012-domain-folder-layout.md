# Group top-level folders by what the tool is for

Accepted on 2026-12-20 by the dotfiles owner.

## Context

The root held 24 folders and 13 files. Two names had stopped describing their
contents: `terminals/` also held shells, mise, and Git tools, and `suckless/`
held the macOS desktop next to Yazi, k9s, and Atuin. Agent config sat in four
places (`ai/`, `opencode/`, `pi/`, `.codex/`), and images and plans each had
their own root folder. A new config had no obvious home.

## Decision

Name each top-level folder for a domain, and give every tool one folder inside
its domain. The map and the placement rules are in
[the architecture guide](../architecture.md#folder-map).

| Before | After |
| --- | --- |
| `terminals/{fish,zsh,nushell,starship,mise}`, `suckless/atuin` | `shell/` |
| the rest of `terminals/` | `terminals/` (unchanged) |
| `suckless/mac_os/{spaceman,sketchybar,karabiner,appswitcher}`, `wallpapers/` | `desktop/` |
| `suckless/mac_os/{zed,cursor}`, `.doom.d`, `.ideavimrc` | `editors/` |
| `config/`, `suckless/{yazi,k9s,superfile}`, `terminals/gh-dash`, `browser/`, `.irbrc` | `tools/` |
| `opencode/`, `pi/` | `ai/opencode/`, `ai/pi/` |
| `plans/`, `examples/` | `docs/` |

The same change deleted files with no remaining user: the Nix and Home Manager
flake and its bootstrap task (last used in April 2024), generated HTML copies of
the Markdown docs, backup and log files, the `bin/` Emacs helpers, and four
scripts that nothing called.

## Alternatives and trade-offs

- **Rename `terminals/` to `terminal/`.** Rejected: about 100 absolute paths in
  tmux, Herdr, and Rex configs name `terminals/`, and the plural reads the same.
- **Move `nvim/` into `editors/`.** Rejected: it is the most edited folder, and
  `AGENTS.md`, StyLua, and `.luarc.json` address it from the root. The cost is
  that `editors/` does not hold the main editor.
- **Move `raycast/` into `desktop/`.** Deferred: Raycast stores its script
  folder in its own database, so the repo cannot show which path it reads.
- **Keep the old names and only delete dead files.** Cheaper, but the next
  config would still have no obvious home.

Configs name each other by absolute path, so every move rewrites those paths and
relinks the machine. The move touched about 130 path references in 32 files and
relinked about 40 symlinks.

## Verification and rollback

The bootstrap engine check, the setup-screen suite, and a live
`--links-only --dry-run` of every task (`Conflicts: 0`) passed after the move.
The bats suite kept its six failures from before the move; they test config
content, not paths.

To roll back, revert the commit and run
`bash bootstrap/bootstrap.sh --tasks ID,ID --links-only --backup` for the
affected tasks.
