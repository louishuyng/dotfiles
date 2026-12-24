-- Plugin management using Neovim 0.12's built-in vim.pack
-- Replaces lazy.nvim

local patches = require('config.plugin_patches')

-- fff searches with a native library that has to match the plugin's version.
vim.api.nvim_create_autocmd('PackChanged', {
  callback = function(args)
    if args.data.spec.name ~= 'fff' or args.data.kind == 'delete' then
      return
    end
    if not args.data.active then
      vim.cmd.packadd('fff')
    end
    require('fff.download').download_or_build_binary()
  end,
})

vim.pack.add({
  -- Core dependencies
  'https://github.com/nvim-lua/plenary.nvim',
  -- 'https://github.com/MunifTanjim/nui.nvim', -- Only noice.nvim needed it.
  'https://github.com/nvim-neotest/nvim-nio',
  -- 'https://github.com/nvim-tree/nvim-web-devicons', -- nvim-material-icon supplies the same module.

  -- Theme
  'https://github.com/catppuccin/nvim',
  'https://github.com/projekt0n/github-nvim-theme',
  -- Unused themes: only catppuccin (dark) and github (light) are in use.
  -- 'https://github.com/folke/tokyonight.nvim',
  -- 'https://github.com/scottmckendry/cyberdream.nvim',
  -- 'https://github.com/sainnhe/gruvbox-material',
  -- 'https://github.com/savq/melange-nvim',
  -- 'https://github.com/craftzdog/solarized-osaka.nvim',
  -- 'https://github.com/Aejkatappaja/cendre',
  -- 'https://github.com/kepano/flexoki-neovim',
  -- 'https://github.com/Mofiqul/dracula.nvim',
  'https://github.com/f-person/auto-dark-mode.nvim',

  -- UI
  'https://github.com/folke/snacks.nvim',
  'https://github.com/DaikyXendo/nvim-material-icon',
  -- noice.nvim removed: vim._core.ui2 handles cmdline/messages in nvim 0.12
  'https://github.com/mrjones2014/smart-splits.nvim',
  'https://github.com/norcalli/nvim-colorizer.lua',
  -- 'https://github.com/rcarriga/nvim-notify', -- Replaced by the snacks notifier.

  -- Editor
  'https://github.com/mg979/vim-visual-multi',
  'https://github.com/folke/todo-comments.nvim',
  'https://github.com/folke/which-key.nvim',
  -- 'https://github.com/dyng/ctrlsf.vim', -- nvim-spectre covers search and replace.
  'https://github.com/stevearc/oil.nvim',
  'https://github.com/echasnovski/mini.bracketed',
  'https://github.com/echasnovski/mini.surround',
  'https://github.com/echasnovski/mini.pairs',
  'https://github.com/nvim-pack/nvim-spectre',
  'https://github.com/numToStr/Comment.nvim',
  'https://github.com/folke/trouble.nvim',
  'https://github.com/CRAG666/code_runner.nvim',
  'https://github.com/OXY2DEV/markview.nvim',

  -- Git
  'https://github.com/NeogitOrg/neogit',
  'https://github.com/sindrets/diffview.nvim',
  'https://github.com/lewis6991/gitsigns.nvim',
  'https://github.com/akinsho/git-conflict.nvim',

  -- Coding / Completion
  -- Pinned to release tags: blink only downloads its prebuilt fuzzy matcher on a tagged checkout.
  { src = 'https://github.com/saghen/blink.cmp', version = vim.version.range('1.*') },
  'https://github.com/L3MON4D3/LuaSnip',
  'https://github.com/rafamadriz/friendly-snippets',
  -- nvim-cmp and its sources: replaced by blink.cmp.
  -- 'https://github.com/hrsh7th/nvim-cmp',
  -- 'https://github.com/saadparwaiz1/cmp_luasnip',
  -- 'https://github.com/hrsh7th/cmp-nvim-lsp',
  -- 'https://github.com/hrsh7th/cmp-buffer',
  -- 'https://github.com/hrsh7th/cmp-cmdline',
  -- 'https://github.com/hrsh7th/cmp-path',

  -- Treesitter
  -- NOTE: After first install run: :lua require('nvim-treesitter').install({})
  'https://github.com/nvim-treesitter/nvim-treesitter',

  -- Testing
  'https://github.com/preservim/vimux',
  'https://github.com/vim-test/vim-test',

  -- Navigation
  { src = 'https://github.com/dmtrKovalenko/fff', version = vim.version.range('0.12') },
  'https://github.com/nvim-telescope/telescope.nvim',
  -- NOTE: After first install, cd into the pack dir for this plugin and run: make
  'https://github.com/nvim-telescope/telescope-fzf-native.nvim',
  'https://github.com/nvim-telescope/telescope-live-grep-args.nvim',
  -- 'https://github.com/nvim-telescope/telescope-file-browser.nvim', -- nvim-tree and oil cover browsing.
  -- Binary is built automatically via the PackChanged autocmd below.
  'https://github.com/desdic/marlin.nvim',
  'https://github.com/nvim-tree/nvim-tree.lua',
  -- 'https://github.com/s1n7ax/nvim-window-picker', -- Tree window picking is disabled.
  -- 'https://github.com/folke/edgy.nvim', -- No layout is configured.
  'https://github.com/folke/flash.nvim',

  -- LSP
  'https://github.com/neovim/nvim-lspconfig',
  'https://github.com/JetBrains/intellij-lsp.nvim',
  'https://github.com/folke/lazydev.nvim',
  'https://github.com/williamboman/mason.nvim',
  'https://github.com/WhoIsSethDaniel/mason-tool-installer.nvim',
  'https://github.com/stevearc/conform.nvim',
  'https://github.com/hedyhli/outline.nvim',
  'https://github.com/rachartier/tiny-inline-diagnostic.nvim',
  'https://github.com/mfussenegger/nvim-lint',
  'https://github.com/scalameta/nvim-metals',

  -- Debug
  'https://github.com/mfussenegger/nvim-dap',
  'https://github.com/rcarriga/nvim-dap-ui',
  'https://github.com/theHamsta/nvim-dap-virtual-text',
  'https://github.com/leoluz/nvim-dap-go',
  'https://github.com/jay-babu/mason-nvim-dap.nvim',

  -- AI
  'https://github.com/github/copilot.vim',
  -- 'https://github.com/NickvanDyke/opencode.nvim',
  -- 'https://github.com/louishuyng/snipai',
}, {
  load = function(plugin)
    patches.apply(plugin)
    vim.cmd.packadd({ plugin.spec.name, bang = vim.v.vim_did_init ~= 1 })
  end,
})

vim.api.nvim_create_user_command('PackClean', function()
  local inactive = {}
  for _, p in ipairs(vim.pack.get()) do
    if not p.active then
      table.insert(inactive, p.spec.name)
    end
  end

  if #inactive == 0 then
    vim.notify('PackClean: no inactive plugins', vim.log.levels.INFO)
    return
  end

  local prompt = ('Remove %d inactive plugin(s)?\n  - %s\n\nProceed?'):format(
    #inactive,
    table.concat(inactive, '\n  - ')
  )
  if vim.fn.confirm(prompt, '&Yes\n&No', 2) == 1 then
    vim.pack.del(inactive)
    vim.notify(('PackClean: removed %d plugin(s)'):format(#inactive), vim.log.levels.INFO)
  end
end, { desc = 'Remove plugins not in vim.pack.add list' })
