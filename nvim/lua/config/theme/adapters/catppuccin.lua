-- Adapter: catppuccin/nvim → semantic palette.
--
-- Preserves the "Cyberpunk Terminal" palette overrides:
--   - mocha (dark)  : Doom One with doom-vibrant accents on a darker base, used by the doom adapter
--   - latte (light) : solarized-leaning colors
--
-- mocha and latte are the two flavors actually used; macchiato/frappe are
-- intentionally not selected here so the color_overrides below always apply.

local M = {}

local opts = {
  background = {
    light = 'latte',
    dark = 'macchiato',
  },
  transparent_background = false, -- disables setting the background color.
  color_overrides = {
    -- Doom One puts blue on keywords and magenta on functions, so mauve and blue swap hues.
    mocha = {
      rosewater = '#f2f4f8',
      flamingo = '#e0b0f0',
      pink = '#c57bdb',
      mauve = '#51afef',
      red = '#ff665c',
      maroon = '#e0b0f0',
      peach = '#e69055',
      yellow = '#fcce7b',
      green = '#7bc275',
      teal = '#4db5bd',
      sky = '#51afef',
      sapphire = '#5cefff',
      blue = '#c57bdb',
      lavender = '#a991f1',
      text = '#dde3ee',
      subtext1 = '#c3c9d4',
      subtext0 = '#a9afba',
      overlay2 = '#8a919b',
      overlay1 = '#737a83',
      overlay0 = '#5f666e',
      surface2 = '#3d424c',
      surface1 = '#2f333c',
      surface0 = '#23262e',
      base = '#16181d',
      mantle = '#111317',
      crust = '#0c0d10',
    },
    macchiato = {
      base = '#0F0F0F',
      mantle = '#1E1F29',
      crust = '#000000',
    },
    latte = {
      rosewater = '#fdf7e8',
      flamingo = '#cb4b16',
      pink = '#d33682',
      mauve = '#6c71c4',
      red = '#dc322f',
      maroon = '#c03260',
      peach = '#cb4b1f',
      yellow = '#b58900',
      green = '#859900',
      teal = '#2aa198',
      sky = '#2398d2',
      sapphire = '#0077b3',
      blue = '#268bd2',
      lavender = '#7b88d3',
      text = '#657b83',
      subtext1 = '#586e75',
      subtext0 = '#073642',
      overlay2 = '#002b36',
      overlay1 = '#839496',
      overlay0 = '#93a1a1',
      base = '#fdf6e3',
      mantle = '#f7f1dc',
      crust = '#f5ecd7',
    },
  },
  highlight_overrides = {
    all = function(colors)
      return {
        TelescopeSelection = { fg = 'None', bg = colors.surface0 },
        WinSeparator = { bg = 'None', fg = colors.overlay0 },
        -- Normal = { bg = 'None' },
        -- NormalNC = { bg = 'None' },
        -- NvimTreeWinSeparator = { bg = colors.mantle, fg = colors.mantle },
      }
    end,
  },
}

function M.setup()
  require('catppuccin').setup(opts)
end

function M.apply(variant)
  vim.o.background = variant == 'light' and 'light' or 'dark'
  vim.cmd.colorscheme('catppuccin')
end

function M.resolve(variant, dark_flavor)
  local flavor = variant == 'light' and 'latte' or dark_flavor or 'macchiato'
  local ok, palettes = pcall(require, 'catppuccin.palettes')
  if not ok then
    return nil
  end
  local c = palettes.get_palette(flavor)
  if not c then
    return nil
  end
  return {
    bg = c.base,
    bg_alt = c.crust,
    bg_dim = c.mantle,
    surface = c.surface0,
    surface_alt = c.surface1,
    overlay = c.overlay0,

    text = c.text,
    subtle = c.subtext0,
    muted = c.overlay1,

    primary = c.green,
    secondary = c.teal,
    tertiary = c.mauve,

    info = c.blue,
    warn = c.peach,
    error = c.red,
    success = c.green,
    attention = c.yellow,

    info_muted = c.sapphire,
    warn_muted = c.peach,
    error_muted = c.maroon,
    success_muted = c.teal,

    -- Catppuccin lacks dim accent backgrounds; surface_alt is the closest
    -- reasonable fallback for badge/diff backgrounds.
    bg_info = c.surface1,
    bg_warn = c.surface1,
    bg_error = c.surface1,
    bg_success = c.surface1,
  }
end

return M
