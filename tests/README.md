# tests

Checks for configs that live in other folders. See the
[architecture guide](../docs/architecture.md#checks) for the full list of checks,
including those kept beside their code (`bootstrap/tests`, `nvim/tests`,
`scripts/tests`).

| Folder | Covers | Run |
| --- | --- | --- |
| `fish/`, `herdr/`, `tmux/` | Fish functions, Herdr config and scripts, tmux agent status from `~/.local/bin/dotbin`, or `$DOTBIN` | `bats -r tests` |
| `sketchybar/` | SketchyBar popup cache | `python3 -m unittest discover -s tests/sketchybar` |
| `pi/` | Pi companion extension | `node --test tests/pi/companion.test.mjs` |
| `docs/` | Relative links in every Markdown file | `bash tests/docs/links.sh` |
