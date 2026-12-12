-- Adapter: Netrunner, the fish intro's phosphor greens, as catppuccin's frappe flavor
-- recolored in adapters/catppuccin.lua. Light falls back to catppuccin latte.

local catppuccin = require('config.theme.adapters.catppuccin')

local M = {}

M.setup = catppuccin.setup

function M.apply(variant)
  vim.o.background = variant == 'light' and 'light' or 'dark'
  vim.cmd.colorscheme(variant == 'light' and 'catppuccin-latte' or 'catppuccin-frappe')
end

function M.resolve(variant)
  local p = catppuccin.resolve(variant, 'frappe')
  if p and variant ~= 'light' then
    -- catppuccin's blue slot holds the bright mint used for functions; info reads as blue.
    p.info = '#5fafff'
  end
  return p
end

return M
