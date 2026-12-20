-- vim-test configuration
-- Auto-detect terminal and set strategy
local function get_strategy()
  -- Neovide is a GUI host: env vars inherited from the launching shell
  -- (TMUX) point at panes we can't actually drive from here,
  -- so always use the in-editor :terminal split.
  if vim.g.neovide then
    return 'neovim'
  end
  if os.getenv('TMUX') then
    return 'vimux'
  end
  return 'neovim' -- plain TUI nvim with no multiplexer
end

vim.g['test#strategy'] = get_strategy()

-- Vimux settings
vim.g['VimuxHeight'] = '15'

-- :terminal split height for the 'neovim' fallback strategy
vim.g['test#neovim#term_position'] = 'belowright 15'
vim.g['test#neovim#start_normal'] = 1 -- enter terminal in normal mode so output stays scrollable

-- Optional: Customize test commands for different languages
-- For Go tests
vim.g['test#go#gotest#options'] = '-v -race -count=1 -timeout=60s'

-- Ensure Jest is enabled for JavaScript/TypeScript files
vim.g['test#javascript#runner'] = 'jest'
vim.g['test#typescript#runner'] = 'jest'
