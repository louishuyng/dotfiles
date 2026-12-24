# Repository architecture

Where each config lives, where it is linked on the machine, and where a new one
goes. Read this before you add, move, or remove a folder.

The repo holds the source of every config. The [bootstrap program](../bootstrap/README.md)
links each source into the home directory, and each tool reads its config from
there. Nothing is copied: an edit in the repo takes effect the next time the tool
reads its config.

```mermaid
flowchart LR
  repo["Repo folders<br/>shell, terminals, nvim, ..."]
  engine["bootstrap<br/>one task per tool"]
  xdg["~/.config/NAME"]
  home["~/.NAME"]
  app["~/Library/<br/>Application Support"]
  tool["Tool reads<br/>its config"]

  repo --> engine
  engine -->|symlink| xdg
  engine -->|symlink| home
  engine -->|symlink| app
  xdg --> tool
  home --> tool
  app --> tool
```

_Bootstrap links repo folders into three places; tools never read the repo path directly._

## Folder map

Top-level folders group configs by what the tool is for, not by who wrote it or
which language it uses. The decision is recorded in
[ADR 0012](adr/0012-domain-folder-layout.md).

| Folder | Holds | Linked to | Bootstrap task |
| --- | --- | --- | --- |
| [`nvim/`](../nvim) | Neovim config. Layout: [nvim-structure.md](nvim-structure.md) | `~/.config/nvim` | `nvim` |
| [`shell/`](../shell/README.md) | Fish, Nushell, Starship, Atuin, mise | `~/.config/fish`, `~/.config/starship.toml`, ... | `fish`, `nushell`, `runtimes` |
| [`terminals/`](../terminals/README.md) | Terminal emulators, multiplexers, and session tools | `~/.config/ghostty`, `~/.tmux.conf`, `~/.config/rex`, ... | `ghostty`, `alacritty`, `tmux`, `cli` |
| [`editors/`](../editors/README.md) | Every editor except Neovim: Doom Emacs, Zed, Cursor, IdeaVim | `~/.doom.d`, `~/.config/zed`, Cursor user folder, `~/.ideavimrc` | `emacs`, `editors` |
| [`desktop/`](../desktop/README.md) | macOS desktop: Spaceman, SketchyBar, Karabiner, wallpapers | `~/.config/sketchybar`, `~/.config/karabiner`, Spaceman support folder | `desktop`, `karabiner` |
| [`tools/`](../tools/README.md) | Command-line tools that are not a shell: Git, gh-dash, Yazi, k9s, Superfile, irb, Vimium | `~/.gitconfig`, `~/.config/yazi`, `~/.irbrc`, ... | `git`, `yazi`, `devops`, `extras`, `runtimes` |
| [`ai/`](../ai/README.md) | Coding-agent instructions, skills, hooks, and per-agent config (OpenCode, Pi, OMP) | `~/.claude`, `~/.codex`, `~/.config/opencode`, `~/.pi`, `~/.omp` | `ai`, `agent_hub` |
| [`raycast/`](../raycast) | Raycast script commands | `~/.config/raycast` | `desktop` |
| [`scripts/`](../scripts/README.md) | Standalone scripts, on `PATH` | `~/.config/scripts` | `core` |
| [`blood/`](../blood/README.md) | `dotbin`, the Blood helper binary for tmux and SketchyBar, and `barkit`, the bar's side of Apple's frameworks | built to `~/.local/bin/dotbin` and `desktop/sketchybar/helper/` | `tmux`, `desktop` |
| [`devops/`](../devops/README.md) | Docker Compose and Helm values for local services | not linked; run in place | none |
| [`bootstrap/`](../bootstrap/README.md) | The installer: entry script, engine, setup screen, checks | not linked | n/a |
| [`tests/`](../tests/README.md) | Checks for configs that live in other folders | not linked | n/a |
| [`docs/`](README.md) | This guide, ADRs, plans, key-binding references, images | not linked | n/a |

The exact link for every file is a `link` line of a task in `bootstrap/tasks_*.go`,
listed in [bootstrap/tasks.go](../bootstrap/tasks.go). Those lines are the source of
truth; this table is a summary.

## Where a new config goes

| The new thing is | Put it in |
| --- | --- |
| A shell, a prompt, shell history, or a runtime manager | `shell/NAME/` |
| A terminal emulator, a multiplexer, or a tool that manages sessions or panes | `terminals/NAME/` |
| An editor other than Neovim | `editors/NAME/` |
| A macOS window, menu bar, or keyboard tool | `desktop/NAME/` |
| Any other command-line tool | `tools/NAME/` |
| An agent config, a skill, or a hook | `ai/` (see [ai/README.md](../ai/README.md)) |
| A script you run by name | `scripts/` |
| A local service definition | `devops/NAME/` |

Do not add a new top-level folder for one tool. Add one only when a whole new
domain appears, and record it in an ADR.

## Languages

Code of our own uses the first of these that fits:

| Order | Language | Use it for |
| --- | --- | --- |
| 1 | Blood | The default: commands, status segments, pickers, macOS helpers (`objc`), local web pages (`http`) |
| 2 | Rust | What Blood cannot do yet, such as an app with its own AppKit views |
| 3 | Go | Bootstrap, which runs before Blood's compiler can, and code that is already Go. Nothing new |
| 4 | Lua | Configs whose host runs Lua: Neovim, Rex |

Write no new shell, JavaScript, TypeScript, Swift or Python. Another language stays only
where its host loads nothing else, such as Fish config or a Pi extension, or where a port is
still due. Both kinds are listed with their reason in
[languages.go](../tests/languages/languages.go), and
`go run tests/languages/languages.go` fails on any other file. Extending that list needs the
owner's agreement.

- A Fish function is only for what must change the shell itself: `cd`, variables, key bindings.
  Anything else is a [`dotbin script`](../scripts/README.md).
- Do not commit what a tool can print, such as completions. Use `__init_cached`.
- GitHub's language bar leaves Blood out, because GitHub does not know the language. The
  check prints the real shares.

## Files that stay at the root

Each of these is read from the repo root by a tool, so it cannot move.

| File | Read by |
| --- | --- |
| `README.md`, `AGENTS.md` | GitHub and coding agents |
| `.gitignore`, `.gitattributes` | Git |
| `.luarc.json` | lua-language-server, for the whole workspace |
| `.codex/config.toml` | Codex, as this project's config |

## Add, move, or remove a config

Bootstrap must rebuild this machine from a fresh checkout, so change the config
and its task in the same commit.

1. Put the folder where the table above says.
2. Add or update its task: follow
   [Maintain the bootstrap](../bootstrap/README.md#maintain-the-bootstrap).
3. Add a row or a name to the folder's `README.md`.
4. Run the checks below.

Moving a folder needs two more steps, because configs name each other by
absolute path (`~/.dotfiles/shell/fish/...`) and live symlinks point at the old
location:

1. Find every reference to the old path: `git grep -n 'old/path'`.
2. Relink the machine: `bash bootstrap/bootstrap.sh --tasks ID --links-only --backup`.
   Until this runs, the tool reads a dangling link.

## Checks

| Check | Command | Covers |
| --- | --- | --- |
| Bootstrap | `(cd bootstrap && go vet . && go test .)` | Every task previews on every platform; links, backups, failures, the setup screen |
| Live links | `bash bootstrap/bootstrap.sh --tasks ID --links-only --dry-run` | `Conflicts: 0` means the machine matches the repo |
| `dotbin` | `(cd blood/dotbin && blood check && blood test)` | Types, ownership, formatting and parsing |
| `barkit` | `(cd blood/barkit && blood pkg fetch && blood check barkit barkit.wifiscan && blood test)` | Types, ownership and parsing |
| App switcher | `(cd desktop/appswitcher && cargo clippy && cargo test)` | Lints, themes and fuzzy search |
| Agent Hub server | `(cd ai/agent-hub/server && blood pkg fetch && blood check hub && blood test)`, then `go -C tests/agenthub test .` | Config edits, sync, usage, hooks, and the HTTP API, on temporary homes |
| Agent Hub UI | `(cd ai/agent-hub && npm run build)` | Types and the production build |
| Pi and OpenCode extensions | `node --test tests/pi/*.test.mjs` | The shared-hook adapters |
| `dotbin` commands | `(cd tests/dotbin && go test .)` | The installed binary: tmux agents and projects, playzones, popups, `scripts/`, `raycast/` |
| Languages | `go run tests/languages/languages.go` | Every file is in a language the [rule](#languages) allows; prints the shares |
| Docs | `go run tests/docs/links.go` | Every relative Markdown link resolves |
| Neovim | `nvim --headless +qa` and `stylua --check nvim/` | Startup and formatting |
