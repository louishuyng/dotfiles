# Neovim search: Telescope to fff, 2026-12-24

File search and grep now use [fff](https://github.com/dmtrKovalenko/fff), a picker with a
Rust search library. Results settle 4 to 10 ms after the last key, against 54 to 1,246 ms
with Telescope.

Milliseconds from the last key until the list stops changing, in a repository of 8,061 files:

| Case | Telescope | snacks | fzf-lua | fff |
| --- | --- | --- | --- | --- |
| Find a file: `button`, first search | 180 | 6 | 11 | 4 |
| Find a file: `button`, later search | 156 | 7 | 5 | 4 |
| Grep `usetranslation`, first search | 315 | – | – | 5 |
| Grep `usetranslation`, later search | 395 | 161 | – | 5 |
| Grep `const`, 53,000 matches, first search | 1246 | – | 2226 | 10 |
| Grep `const`, 53,000 matches, later search | 54 | 152 | 2229 | 6 |

"–" is a case where fewer than four matches were on screen, so it was not counted.

## Why Telescope was slow

Each key waited 100 ms, then started a new `ripgrep` over the whole repository (140 to
380 ms) and turned every match into a Lua table. fff reads the files once, keeps them in
memory and searches them inside Neovim.

An indexed `grep` such as [tgrep](https://github.com/microsoft/tgrep) or
[xgrep](https://github.com/momokun7/xgrep) would only replace the `ripgrep` part, and has no
Neovim picker. It was not measured.

## What still pauses

The first search after a start can hold the screen for 100 to 160 ms while Neovim compiles
the syntax queries of the languages it previews. Later ones do not repeat that work.

Startup went from 378 to 356 ms (median of 15): the replace panel loads on its first use.

## What stayed on Telescope

References, buffers, marks and the other lists. `<leader>fg` still runs `ripgrep` through
Telescope, for ignored files and `ripgrep` flags. So do both searches when Neovim runs in `~` or `/`,
which fff would have to index whole.

## How it was measured

- Apple M3 Pro, macOS 26.6.2, in a 180 × 50 terminal with this config.
- One key every 70 ms, two to four runs per case, in turn. "Later" repeats a search already made once.

[Raw samples](nvim-search-2026-12-24.json) hold every run.
