# shell

Shells and the tools every shell loads. Placement rules and link targets are in
the [architecture guide](../docs/architecture.md#folder-map).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `fish/` | Fish, the primary shell: `alias/`, `functions/`, `env/`, themes | `fish` |
| `zsh/` | Alternative Zsh config with the same aliases | `zsh` |
| `nushell/` | Nushell config | `nushell` |
| `starship/` | Prompt, one file per appearance | `fish` |
| `atuin/` | Shell history | `fish` |
| `mise/` | Global tool versions and default npm packages | `runtimes` |

Fish, Zsh, and Nushell source their own files by absolute path
(`~/.dotfiles/shell/...`). Renaming a folder here means rewriting those lines.
