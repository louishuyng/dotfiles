-- Enable Lua loader for ~30% startup improvement (nvim 0.12)
vim.loader.enable()

-- Disable unused built-in plugins
vim.g.loaded_gzip = 2
vim.g.loaded_matchit = 1
vim.g.loaded_matchparen = 1
vim.g.loaded_netrwPlugin = 1
vim.g.loaded_rplugin = 1
vim.g.loaded_tarPlugin = 1
vim.g.loaded_tohtml = 1
vim.g.loaded_tutor = 1
vim.g.loaded_zipPlugin = 2

-- Enable built-in optional plugins (nvim 1.12)
vim.cmd.packadd('nvim.undotree')

-- Plugins still call names Nvim 0.14 deprecates (lazydev, copilot.vim, todo-comments), which warns on
-- every start. Point the old names at their replacements; drop this once the plugins catch up.
for old, new in pairs({
  uri_from_bufnr = 'from_buf',
  uri_to_fname = 'to_fname',
  uri_from_fname = 'from_fname',
  uri_to_bufnr = 'to_buf',
}) do
  vim[old] = vim.uri[new]
end
vim.treesitter.get_captures_at_pos = function(buf, row, col)
  return vim.treesitter.get_captures(buf, { row, col })
end

-- Leader keys (must be set before plugins load)
vim.g.mapleader = ' '
vim.g.maplocalleader = ','

-- Plugin Configuration
require('config')

-- Key Bindings
require('mappings')

-- Auto Setup
require('cmds')

-- UI Setup
require('ui')

-- Basic Vim Options
require('options')
