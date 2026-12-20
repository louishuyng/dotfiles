# editors

Every editor except Neovim, which keeps its own top-level folder
([nvim/](../nvim), [layout](../docs/nvim-structure.md)). Placement rules and link
targets are in the [architecture guide](../docs/architecture.md#folder-map).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `doom/` | Doom Emacs config, linked to `~/.doom.d`. Keys: [key-bindings-emacs.md](../docs/key-bindings-emacs.md) | `emacs` |
| `zed/` | Zed settings and keymap. Keys: [key-bindings-zed.md](../docs/key-bindings-zed.md) | `editors` |
| `cursor/` | Cursor settings, keybindings, tasks | `editors` |
| `ideavim/` | `.ideavimrc` for JetBrains IDEs | `emacs` |
