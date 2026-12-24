vim.keymap.set('n', '<leader>R', function()
  local spectre = require('spectre')
  spectre.setup({
    highlight = {
      replace = 'SpectreReplace',
    },
    mapping = {
      ['send_to_qf'] = {
        map = '<C-q>',
        desc = 'send all items to quickfix',
      },
    },
  })
  spectre.toggle()
end, { desc = 'Toggle Spectre' })
