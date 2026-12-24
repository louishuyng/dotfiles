# tests

Checks for configs that live in other folders. See the
[architecture guide](../docs/architecture.md#checks) for the full list of checks,
including those kept beside their code (`bootstrap/`, `nvim/tests`).

| Folder | Covers | Run |
| --- | --- | --- |
| `dotbin/` | The `dotbin` commands for tmux, Rex and SketchyBar and the files in `scripts/`, run against stand-in programs. Uses `~/.local/bin/dotbin` or `$DOTBIN` | `go -C tests/dotbin test .` |
| `agenthub/` | The [Agent Hub server](../ai/agent-hub/server), against its Go predecessor from Git history: the same requests on two copies of a temporary home, then every reply and file compared. The pages are tested on their own. Needs the full history and the pinned Blood | `go -C tests/agenthub test .` |
| `pi/` | The Pi and OpenCode adapters for shared hooks, against a freshly built Agent Hub | `node --test tests/pi/*.test.mjs` |
| `languages/` | The [language rule](../docs/architecture.md#languages), and how much each language holds | `go run tests/languages/languages.go` |
| `docs/` | Relative links in every Markdown file | `go run tests/docs/links.go` |
