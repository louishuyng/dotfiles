# ai

Everything coding agents read: instructions, skills, hooks, and per-agent config.
Placement rules and link targets are in the
[architecture guide](../docs/architecture.md#folder-map).

| Path | Holds | Linked to |
| --- | --- | --- |
| `AGENTS.md`, `RTK.md` | Global instructions shared by every agent | `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.omp/agent/AGENTS.md`, ... |
| `skills/` | Shared skills, one folder each | each agent's skills folder |
| `hooks/` | Hook definitions per agent | `~/.codex/hooks.json`, `~/.cursor/hooks.json` |
| `plugins/` | Agent plugins, such as the OpenCode shared hooks | read by path |
| `config/` | OMP config, the status line, and the shared MCP setup | `~/.omp/agent/`, `~/.config/ccstatusline/` |
| `opencode/` | OpenCode config and agents. See [opencode/README.md](opencode/README.md) | `~/.config/opencode/` |
| `pi/` | Pi extensions, themes, skills, settings. See [pi/README.md](pi/README.md) | `~/.pi` |
| `agent-hub/` | Local dashboard that manages skills and MCP servers across agents. See [agent-hub/README.md](agent-hub/README.md) | runs as a login service |
| `vendor/` | Third-party skills, vendored | not linked |

The `ai` bootstrap task creates the links; `agent_hub` builds and starts the
dashboard. Decisions behind this layout:
[ADR 0006](../docs/adr/0006-shared-agent-setup.md) and
[ADR 0003](../docs/adr/0003-local-agent-hub.md).

`pi/` is linked as a whole folder, so Pi also writes its sessions and login state
there. `.gitignore` tracks only the files listed above.

## OMP keybindings

Suggestion lists and pickers use `Ctrl+J` / `Ctrl+N` to move down and `Ctrl+K` / `Ctrl+P` to
move up. `Alt+P` opens the temporary model picker, `Alt+M` the model roles. `Ctrl+J` needs a
terminal that sends it as its own key (Kitty keyboard encoding).

`Ctrl+G` opens the session's repository in Zed. `Ctrl+E` edits the unsent draft in Vim: `:wq`
keeps it, `:q!` discards the edits. The bindings live in `config/native-omp-keybindings.yml`,
which the `ai` task links to `~/.omp/agent/keybindings.yml`. Restart OMP after changing them.
