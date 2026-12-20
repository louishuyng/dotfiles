-- Adapter: Doom One, as catppuccin's mocha flavor recolored in adapters/catppuccin.lua.
-- Light falls back to catppuccin latte.

local catppuccin = require('config.theme.adapters.catppuccin')

local M = {}

M.setup = catppuccin.setup

function M.apply(variant)
  vim.o.background = variant == 'light' and 'light' or 'dark'
  vim.cmd.colorscheme(variant == 'light' and 'catppuccin-latte' or 'catppuccin-mocha')
end

function M.resolve(variant)
  local p = catppuccin.resolve(variant, 'mocha')
  if p and variant ~= 'light' then
    -- catppuccin's blue slot holds Doom's magenta; info reads as blue.
    p.info = '#51afef'
    -- picker sits on the chrome layer, like the tree and statusline
    p.picker_bg = p.bg_alt
  end
  return p
end

return M
