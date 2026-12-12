vim.api.nvim_create_autocmd('BufEnter', {
  pattern = '*.rb',
  callback = function()
    vim.keymap.set('n', '<leader>mu', ':Rails db:migrate<CR>', { buf = 0 })
    vim.keymap.set('n', '<leader>md', ':Rails db:rollback<CR>', { buf = 0 })
  end,
})
