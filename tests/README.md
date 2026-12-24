# tests

Checks for configs that live in other folders. See the
[architecture guide](../docs/architecture.md#checks) for the full list of checks,
including those kept beside their code (`bootstrap/`, `nvim/tests`).

| Folder | Covers | Run |
| --- | --- | --- |
| `fish/`, `herdr/`, `tmux/` | Fish functions, Herdr config, and the `dotbin` commands for tmux and Herdr, from `~/.local/bin/dotbin` or `$DOTBIN` | `bats -r tests` |
| `scripts/` | The files in `scripts/` and `raycast/`, run as they are | `bats tests/scripts` |
| `sketchybar/` | SketchyBar popup cache, through `~/.local/bin/dotbin` or `$DOTBIN` | `python3 -m unittest discover -s tests/sketchybar` |
| `pi/` | Pi companion extension; the Pi and OpenCode adapters for shared hooks, against a freshly built Agent Hub | `node --test tests/pi/*.test.mjs` |
| `docs/` | Relative links in every Markdown file | `go run tests/docs/links.go` |
