# AGENTS.md - Coding Agent Instructions

## Project Overview

This is a personal dotfiles repository managing development environment configuration for macOS.
Primary components: Neovim (Lua), Fish shell, Tmux, Ghostty terminal, Spaceman window
manager, SketchyBar, and Karabiner. There is no traditional build system or CI pipeline;
each component has its own check.

## Repository Structure

```
nvim/              Neovim config (Lua) - the largest and most actively edited component
  lua/plugins/     Plugin declarations (lazy.nvim spec tables)
  lua/config/      Plugin configuration (cores/, libs/, lsp/)
  lua/mappings/    Keybindings organized by domain (editor/, languages/, source_control/, utils/)
  lua/cmds/        Autocommands
  lua/options/     Vim options
  lua/ui/          Statusline, winbar, buffer UI, dashboard
  lua/utils/       Small utility modules
  lua/functions/   Custom Lua functions
shell/             Shells and what they load (fish/, nushell/, starship/, atuin/, mise/)
terminals/         Terminal emulators, multiplexers, session tools (ghostty/, tmux/, rex/, sesh/)
editors/           Editors other than Neovim (doom/, zed/, cursor/, ideavim/)
desktop/           macOS desktop (spaceman/, sketchybar/, karabiner/, appswitcher/, wallpapers/)
tools/             Other command-line tools (git/, gh-dash/, yazi/, k9s/, superfile/, irb/, vimium/)
ai/                Agent instructions, skills, hooks, and per-agent config (opencode/, pi/, agent-hub/)
bootstrap/         Machine setup: bootstrap.sh (entry), Go program (tasks, engine, setup screen)
scripts/           Standalone scripts on PATH
blood/dotbin/      Blood helper binary for tmux and SketchyBar
blood/barkit/      Blood helper binary for what the bar needs Apple's frameworks for
raycast/           Raycast script commands
devops/            Docker compose files and Helm values for local services
tests/             Checks for configs in other folders (Go, node --test)
docs/              architecture.md (folder map), adr/, plans/, key-binding references
```

Every top-level folder has a `README.md` that lists its contents and links to
[docs/architecture.md](docs/architecture.md). That guide holds the folder map, the
rules for where a new config goes, and the full list of checks. Keep a folder's
README and the guide's folder map in step with any folder you add, move, or remove.

## Build / Lint / Test Commands

There is no unified build or test system. Validation is done per-component:

### Neovim (Lua)
```bash
# Format all Lua files with StyLua (config: nvim/.stylua.toml)
stylua nvim/

# Check a single file
stylua --check nvim/lua/plugins/editor.lua

# Lint Lua (configured via .luarc.json at repo root)
# The luarc disables: different-requires, redefined-local, unused-local,
# cast-local-type, duplicate-index, undefined-global, deprecated, assign-type-mismatch
# Globals: vim, describe, it, before_each, after_each, _lazygit_toggle

# Open Neovim and verify no errors on startup
nvim --headless "+Lazy! sync" +qa

# Check health inside Neovim
# :checkhealth
```

### Shell Scripts
```bash
# Lint Fish scripts
fish --no-execute shell/fish/config.fish

# Format Fish scripts (used by conform.nvim)
fish_indent -w shell/fish/config.fish

# Lint Bash scripts with shellcheck
shellcheck bootstrap/bootstrap.sh

# Format Bash with shfmt (used by conform.nvim)
shfmt -w bootstrap/bootstrap.sh
```

### Bootstrap
```bash
# Every task previews on every platform; backups, failures, and the setup screen
(cd bootstrap && go vet . && go test .)

# Preview a task without changing anything
bash bootstrap/bootstrap.sh --tasks fish --dry-run
```

### SketchyBar
```bash
# Restart sketchybar after config changes
sketchybar --reload
# The bar itself is blood/dotbin/bar*.blood: rebuild dotbin first (blood/README.md)
```

## Bootstrap Maintenance

`bash bootstrap/bootstrap.sh` must be able to rebuild this machine from a fresh
checkout. Keep it true in the same change that touches a config:

- **Adding** a config directory, a tool, or a symlink target: add or extend its
  task in `bootstrap/` (a row in `tasks.go` plus its function in `tasks_*.go`).
- **Removing or renaming** a config directory: remove or update its task, its
  links, its mentions in `bootstrap/README.md`, and its row in the folder's
  `README.md` and in `docs/architecture.md`. Rewrite absolute `~/.dotfiles/...`
  paths that name it (`git grep`), then relink with `--links-only`. A task that links a missing
  path fails the tests.
- **Changing** a package a config needs, or where a config is linked: update the
  task's `packages`/`casks`/`link*` lines.
- Run `(cd bootstrap && go vet . && go test .)` after any bootstrap edit.

The task list lives only in `bootstrap/tasks.go`. Steps and file roles are in
[bootstrap/README.md](bootstrap/README.md#maintain-the-bootstrap).

## Languages

Write code in the first of these that fits: **Blood, Rust, Go, Lua**. Never add shell,
JavaScript, TypeScript, Swift or Python, not even for a small helper or a test. When you change
a file that is still in one of those, prefer porting it. What each language is for, and the
few allowed exceptions: [docs/architecture.md](docs/architecture.md#languages).

```bash
go run tests/languages/languages.go   # run after adding any file
```

## Code Style Guidelines

### Lua (Neovim config)

**Formatter**: StyLua (config at `nvim/.stylua.toml`)
- Column width: 120
- Indent: 2 spaces
- Quote style: auto-prefer-single (use single quotes `'` by default)
- Call parentheses: Input style
- Line endings: Unix (LF)

**Imports and module loading**:
- Use `require 'module.path'` with single quotes (no parentheses for simple strings)
- Use `require('module')` with parentheses only when chaining or assigning inline
- Module paths use dots: `require 'config.cores.telescope'`
- LSP server requires use slashes: `require 'config/lsp/servers/lua'`
- Group requires logically with blank lines between sections
- Entry-point files (init.lua) just list requires, no logic

**Plugin declarations** (lua/plugins/*.lua):
- Return a table of plugin specs: `return { { 'author/plugin', ... }, ... }`
- Always specify lazy-loading: `event`, `cmd`, `ft`, or `keys`
- Use `config = function() ... end` for complex setup, `opts = {}` for simple
- Comment out unused plugins rather than deleting them (preserves history)

**Keymaps**:
- Standard opts pattern: `local opt = { silent = true, noremap = true }`
- Use `vim.keymap.set(mode, lhs, rhs, opts)` (not legacy vim.api.nvim_set_keymap)
- Add `desc` field to all keymaps for which-key discoverability
- Leader is Space, local leader is Comma

**Error handling**:
- Use `pcall` for optional module loading: `local ok, mod = pcall(require, 'module')`
- Early-return pattern on failure: `if not ok then return end`
- Guard against nil: check `if not client then return end`

**Naming conventions**:
- Files: lowercase with underscores (`git_blame_toggle.lua`, `vim_enter.lua`)
- Variables: snake_case (`local augroup`, `local mode_component`)
- Module directories: lowercase, no underscores (`config`, `mappings`, `plugins`)
- Constants/globals: `vim.g.*` for global editor state

**General patterns**:
- LSP config uses `vim.lsp.config()` + `vim.lsp.enable()` pattern (Neovim 0.11+)
- Formatters configured via conform.nvim (see `config/lsp/register_formatters.lua`)
- Linting via nvim-lint
- Testing via vim-test with tmux (vimux)/:terminal strategy auto-detection
- Treesitter for syntax; disable built-in plugins for performance

### Fish Shell

- Aliases go in `shell/fish/alias/` organized by domain (git.fish, devops.fish, etc.)
- Functions go in `shell/fish/functions/` (one per file), only when they change the shell itself;
  other commands go in `blood/dotbin` with a launcher in `scripts/`
- Environment variables in `shell/fish/env/` split by OS (mac.fish, linux.fish)
- Use `set -gx` for global exports, `set -U` for universal variables
- Format with `fish_indent`

### Bash (bootstrap/scripts)

- Start with `#! /bin/bash` and `set -e`
- Use helper functions for output: `info()`, `success()`, `fail()`
- Use `read -r -p` for interactive prompts
- Quote all variable expansions
- Format with `shfmt`, lint with `shellcheck`

### TOML / Config Files

- Spaceman config: `desktop/spaceman/config.toml` (validate with `spaceman config-check`)
- Ghostty config: `terminals/ghostty/config` (key = value format, no extension)
- Alacritty: `terminals/alacritty/alacritty.toml`
- StyLua: `nvim/.stylua.toml`
- Yazi: `tools/yazi/*.toml`

## Git Conventions

- Commit messages: lowercase, short, descriptive
- Prefixes used: `feat:`, `fix:`, `setup`, `update`, `add`, `build`
- Examples from history: `feat: update config`, `fix diagnostic api is deprecated`,
  `setup wezterm flow`, `build theme with lush`
- Git aliases defined in `tools/git/.gitconfig` (co, br, ci, st, sync, lol, graph)
- Uses git-delta as pager, p4merge for diff/merge tool

## MCP Servers

Every agent (Claude, Codex, Pi, and the rest) runs the same MCP servers. The source of
truth is `ai/config/shared-setup.json`; Agent Hub syncs it into each agent's native config.
Add, change, or remove a server there, not with `claude mcp add`, `pi mcp add`, or a hand
edit of a native file. After a sync, confirm each agent reports the server connected.

## Symlink Architecture

Configs are symlinked from this repo to their expected system locations:
- `nvim/` -> `~/.config/nvim/`
- `shell/fish/` -> `~/.config/fish/`
- `terminals/ghostty/` -> `~/.config/ghostty/`
- `desktop/sketchybar/` -> `~/.config/sketchybar/`
- The full map is in [docs/architecture.md](docs/architecture.md#folder-map)
- Bootstrap tasks create symlinks with conflict backups (see `link()` in bootstrap/engine.go)

## Key Tools and Versions

- Editor: Neovim (latest) with lazy.nvim plugin manager
- Shell: Fish (primary), Nushell (secondary)
- Terminal: Ghostty (primary)
- Window Manager: Spaceman (tiling)
- Menu Bar: SketchyBar
- Version Manager: mise (asdf-compatible)
- Font: JetBrains Mono Nerd Font
