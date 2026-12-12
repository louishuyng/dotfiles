-- Adapter: catppuccin/nvim → semantic palette.
--
-- Preserves the "Cyberpunk Terminal" palette overrides:
--   - mocha (dark)  : Doom One with doom-vibrant accents on the terminal's background, used by the doom adapter
--   - frappe (dark) : Netrunner, the fish intro's phosphor greens, used by the netrunner adapter
--   - latte (light) : solarized-leaning colors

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
      -- accents, text and surfaces are nudged to the terminal's palette (terminals/rex/themes/netrunner)
      rosewater = '#f2f4f8',
      flamingo = '#e0b0f0',
      pink = '#bd5eff',
      mauve = '#51afef',
      red = '#ff3f81',
      maroon = '#e0b0f0',
      peach = '#e69055',
      yellow = '#ffd75f',
      green = '#00d75f',
      teal = '#00d7af',
      sky = '#51afef',
      sapphire = '#00e5ff',
      blue = '#bd5eff',
      lavender = '#a991f1',
      text = '#c6d0f5',
      subtext1 = '#b0bad9',
      subtext0 = '#99a3bf',
      overlay2 = '#808a86',
      overlay1 = '#6b756f',
      overlay0 = '#566059',
      surface2 = '#37423b',
      surface1 = '#26302a',
      surface0 = '#1a221d',
      -- the terminal's background (terminals/rex/themes/netrunner), so nvim has no seam against it
      base = '#0b0f0c',
      mantle = '#090c0a',
      crust = '#070a08',
    },
    -- Greens run keyword → function → cursor like the intro avatar's gradient; amber marks constants.
    frappe = {
      rosewater = '#00ff87',
      flamingo = '#87ffd7',
      pink = '#d787ff',
      mauve = '#00d75f',
      red = '#ff5f6e',
      maroon = '#a8c9b0',
      peach = '#ffb454',
      yellow = '#d7ff87',
      green = '#8fe0a8',
      teal = '#5fffd7',
      sky = '#5fd7af',
      sapphire = '#5fd7ff',
      blue = '#00ff87',
      lavender = '#c6d0f5',
      text = '#c6d0f5',
      subtext1 = '#b0bad9',
      subtext0 = '#99a3bf',
      overlay2 = '#808a86',
      overlay1 = '#6b756f',
      overlay0 = '#566059',
      surface2 = '#37423b',
      surface1 = '#26302a',
      surface0 = '#1a221d',
      base = '#0b0f0c',
      mantle = '#080b09',
      crust = '#050706',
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
    -- folders in the terminal's folder green (ANSI blue slot of the netrunner theme)
    mocha = function()
      local folder = { fg = '#00ff87' }
      return {
        Directory = folder,
        NvimTreeFolderName = folder,
        NvimTreeOpenedFolderName = { fg = folder.fg, bold = true },
        NvimTreeEmptyFolderName = folder,
        NvimTreeFolderIcon = folder,
      }
    end,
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
