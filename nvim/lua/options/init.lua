vim.g.loaded_perl_provider = 0
vim.g.loaded_node_provider = 0
vim.g.loaded_ruby_provider = 0

-- Keep the pynvim host independent of the current project's mise Python.
-- Create it with: python3 -m venv ~/.local/share/nvim/pynvim && ~/.local/share/nvim/pynvim/bin/pip install pynvim
local python_host = vim.fn.expand('~/.local/share/nvim/pynvim/bin/python3')
if vim.fn.executable(python_host) == 1 then
  vim.g.python3_host_prog = python_host
end

local opt = vim.opt

vim.g.transparent_enabled = false

-- GUI Font settings (for Neovide, VimR, or other GUI clients)
if vim.g.neovide then
  -- Font configuration
  vim.o.guifont = 'JetBrainsMono Nerd Font:h13'

  -- Minimal UI - hide toolbar, title bar, and menubar
  vim.g.neovide_title_hidden = true
  vim.g.neovide_show_border = false
  vim.g.neovide_fullscreen = false
  -- Force a blank window title — without this, macOS falls back to the
  -- app name ("Neovide") in the buttonless titlebar.
  vim.opt.title = true
  vim.opt.titlestring = ' '

  -- Cursor animation (disabled)
  vim.g.neovide_cursor_animation_length = 0
  vim.g.neovide_cursor_trail_size = 0

  -- Window appearance - minimal padding
  vim.g.neovide_padding_top = 0
  vim.g.neovide_padding_bottom = 0
  vim.g.neovide_padding_right = 0
  vim.g.neovide_padding_left = 0
  vim.g.neovide_floating_blur_amount_x = 2.0
  vim.g.neovide_floating_blur_amount_y = 2.0

  -- Performance
  vim.g.neovide_refresh_rate = 60
  vim.g.neovide_refresh_rate_idle = 5
  vim.g.neovide_no_idle = false
  vim.g.neovide_confirm_quit = true

  -- Visual effects
  vim.g.neovide_opacity = 1.0
  vim.g.neovide_hide_mouse_when_typing = true
  vim.g.neovide_underline_stroke_scale = 1.0
  vim.g.neovide_scroll_animation_length = 0.3
  vim.g.neovide_scroll_animation_far_lines = 1

  -- macOS specific
  vim.g.neovide_input_macos_option_key_is_meta = 'both'
end

vim.g.default_dark_theme = 'night'
vim.g.default_light_theme = 'light'

vim.g.home_dir = '/Users/louishuyng'
vim.g.work_project_dir = vim.g.home_dir .. '/LX14/projects'
vim.g.work_repository_dir = vim.g.home_dir .. '/LX14/repository/github.com'

vim.g.auto_format = true

-- Mise Integration
vim.env.PATH = vim.env.HOME .. '/.local/share/mise/shims:' .. vim.env.PATH

-- Ignore compiled files
opt.wildignore = '__pycache__'
opt.wildignore:append { '*.o', '*~', '*.pyc', '*pycache*' }
opt.wildignore:append { 'Cargo.lock', 'Cargo.Bazel.lock' }

opt.cursorline = true
opt.showmode = false
opt.showcmd = true
opt.shortmess:append('WcCsS') -- Suppress common messages (keep intro screen)
opt.incsearch = true -- Makes search act like search in modern browsers
opt.showmatch = true -- show matching brackets when text indicator is over them
opt.number = true -- But show the actual number for the line we're on
opt.ignorecase = true -- Ignore case when searching...
opt.smartcase = true -- ... unless there is a capital letter in the query
opt.hidden = true -- I like having buffers stay around
opt.splitright = true -- Prefer windows splitting to the right opt.splitbelow = false -- Prefer windows splitting to the top
opt.updatetime = 250 -- Make updates happen faster
opt.hlsearch = true -- I wouldn't use this without my DoNoHL function
opt.scrolloff = 10 -- Make it so there are always ten lines below my cursor
opt.list = true -- Show some invisible characters (tabs...)
-- Modern listchars for better visibility
opt.listchars = {
  tab = '→ ',
  trail = '·',
  nbsp = '␣',
  extends = '⟩',
  precedes = '⟨',
}
opt.laststatus = 3 -- Always display the status line
opt.showtabline = 1 -- Tabs only when 2+ exist; buffers live in the winbar (ui/bufferline.lua)
opt.relativenumber = true -- Relative line numbers

-- Tabs
opt.autoindent = true
opt.cindent = true
opt.wrap = true

opt.expandtab = true
opt.shiftwidth = 2
opt.smartindent = true

opt.breakindent = true
opt.showbreak = string.rep(' ', 3) -- Make it so that long lines wrap smartly
opt.linebreak = true

-- Modern, elegant fillchars
opt.fillchars = {
  eob = ' ', -- end of buffer
  fold = ' ',
  foldopen = '▾',
  foldclose = '▸',
  foldsep = '│',
  diff = '╱',
  msgsep = '─',
  horiz = '─',
  horizup = '┴',
  horizdown = '┬',
  vert = '│',
  vertleft = '┤',
  vertright = '├',
  verthoriz = '┼',
}

opt.foldmethod = 'indent'
opt.foldenable = false
opt.foldlevel = 99

opt.belloff = 'all' -- Just turn the dang bell off

opt.inccommand = 'split'
opt.swapfile = false -- Living on the edge
opt.shada = { '!', "'1000", '<50', 's10', 'h' }

opt.mouse = 'a'

-- set joinspaces
opt.joinspaces = false -- Two spaces and grade school, we're done

-- Smooth cursor line and column
opt.cursorlineopt = 'both'

vim.opt.diffopt = {
  'internal',
  'filler',
  'closeoff',
  'hiddenoff',
  'algorithm:minimal',
}

vim.opt.undofile = true
vim.opt.signcolumn = 'yes'

-- UNDOFILE
vim.opt.undofile = true
vim.opt.undodir = vim.fn.expand('~/.vim/undodir')

-- Builtin plugins disabled in init.lua

-- RUST
vim.g.rust_recommended_style = 1

-- Golang
vim.api.nvim_create_autocmd('FileType', {
  pattern = 'go',
  callback = function()
    vim.bo.expandtab = false
    vim.bo.shiftwidth = 2
    vim.bo.softtabstop = 2
    vim.bo.tabstop = 2
    vim.wo.list = false
  end,
})

-- Enable spell only for text filetypes
vim.api.nvim_create_autocmd('FileType', {
  pattern = { 'markdown', 'text', 'gitcommit' },
  callback = function()
    vim.opt_local.spell = true
  end,
})

-- LSP
vim.g.auto_format = true

-- Grep
vim.opt.grepprg = 'rg --vimgrep --smart-case --follow'
-- It auto-attaches to buffers with treesitter/LSP and leaves the rest empty.

-- Performance
vim.opt.synmaxcol = 500

-- AI
vim.g.copilot_enabled = true
-- Run Mason's copilot server directly: copilot.vim's default npx launch takes
-- ~30s and serializes every nvim session behind one npm lock.
local copilot_server = vim.fn.stdpath('data') .. '/mason/bin/copilot-language-server'
if vim.fn.executable(copilot_server) == 1 then
  vim.g.copilot_command = copilot_server
end

-- Clipboard
vim.opt.clipboard:append('unnamedplus')

opt.cmdheight = 0 -- Height of the command bar

local cmdheight_group = vim.api.nvim_create_augroup('KeepCmdheightZero', { clear = true })
-- Defer the reset so UI2 receives its own OptionSet event and hides the command bar.
local reset_cmdheight = vim.schedule_wrap(function()
  if vim.o.cmdheight ~= 0 then
    vim.o.cmdheight = 0
  end
end)

vim.api.nvim_create_autocmd('OptionSet', {
  group = cmdheight_group,
  pattern = 'cmdheight',
  callback = reset_cmdheight,
})
vim.api.nvim_create_autocmd({ 'VimEnter', 'TabEnter', 'VimResized' }, {
  group = cmdheight_group,
  callback = reset_cmdheight,
})
