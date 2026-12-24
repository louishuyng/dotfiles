local telescope = require('telescope')
local builtin = require('telescope.builtin')
local telescope_theme = require('config.cores.telescope.theme').dropdown_theme

-- The picker <leader>fl brings back: fff keeps its own last search.
local last_fff
vim.api.nvim_create_autocmd('FileType', {
  pattern = 'TelescopePrompt',
  callback = function()
    last_fff = nil
  end,
})

local function open_fff(picker, opts)
  last_fff = picker
  require('fff')[picker](opts)
end

-- fff refuses to index these two, which hold every repo at once.
local function can_index()
  local cwd = vim.uv.cwd()
  return cwd ~= vim.uv.os_homedir() and cwd ~= '/'
end

local function grep_with_ripgrep()
  local opts = telescope_theme('LiveGrep', true)
  opts.debounce = 100
  telescope.extensions.live_grep_args.live_grep_args(opts)
end

vim.keymap.set('n', '<c-p>', function()
  if not can_index() then
    return builtin.find_files(telescope_theme('Files'))
  end
  open_fff('find_files', { title = 'Files', prompt = 'Files: ', preview = { enabled = false } })
end, { silent = true, noremap = true, desc = 'Find files' })

vim.keymap.set('n', '<leader>fi', function()
  builtin.find_files(telescope_theme('Files', false, true))
end, { silent = true, noremap = true, desc = 'Find files include ignore' })

vim.keymap.set('n', '<leader>fb', function()
  return builtin.buffers(telescope_theme('Buffers'))
end, { silent = true, noremap = true, desc = 'List buffers' })

vim.keymap.set('n', '<leader>/', function()
  if not can_index() then
    return grep_with_ripgrep()
  end
  open_fff('live_grep', { prompt = 'LiveGrep: ' })
end, { silent = true, noremap = true, desc = 'Grep words' })

-- ripgrep with its own flags, for ignored files and patterns fff does not take
vim.keymap.set(
  'n',
  '<leader>fg',
  grep_with_ripgrep,
  { silent = true, noremap = true, desc = 'Grep with ripgrep flags' }
)

vim.keymap.set('n', '<leader>fm', function()
  return builtin.marks(telescope_theme('Marks'))
end, { silent = true, noremap = true, desc = 'List marks' })

vim.keymap.set('n', '<leader>fj', function()
  return builtin.jumplist(telescope_theme('Jumplist', true))
end, { silent = true, noremap = true, desc = 'List jumplist' })

vim.keymap.set('n', 'gr', function()
  builtin.lsp_references(telescope_theme('References', true))
end, { silent = true, noremap = true, desc = 'Find references' })

-- TODO list
vim.keymap.set('n', '<leader>td', ':TodoTelescope<CR>', { silent = true, noremap = true, desc = 'List todo list' })

-- prefix with <leader>f
vim.keymap.set('n', '<leader>f/', function()
  return builtin.current_buffer_fuzzy_find(telescope_theme('CurrentBuffer'))
end, { silent = true, noremap = true, desc = 'Search in current buffer' })

vim.keymap.set('n', '<leader>fr', function()
  local theme_opts = telescope_theme('Recent Files')
  theme_opts.cwd_only = true
  builtin.oldfiles(theme_opts)
end, { silent = true, noremap = true, desc = 'Search recent files in project' })

vim.keymap.set('n', '<leader>fR', function()
  local theme_opts = telescope_theme('Recent Files (All)')
  builtin.oldfiles(theme_opts)
end, { silent = true, noremap = true, desc = 'Search all recent files' })

-- searching vim built-in
vim.keymap.set('n', 'g?', function()
  return builtin.help_tags(telescope_theme('HelpTags'))
end, { silent = true, noremap = true, desc = 'Open help tags' })

vim.keymap.set('n', '<leader><BS>', function()
  builtin.keymaps(telescope_theme('Keymaps'))
end, { silent = true, noremap = true, desc = 'List keymaps' })

vim.keymap.set('n', '<leader>"', function()
  builtin.registers(telescope_theme('Registers'))
end, { silent = true, noremap = true, desc = 'List registers' })

-- vim config
vim.keymap.set(
  'n',
  '<leader>vc',
  ':Telescope find_files prompt_title=<VimRC> cwd=~/.dotfiles hidden=true<CR>',
  { silent = true, noremap = true, desc = 'Find vim configurations' }
)

-- Resume Previous Telescope
vim.keymap.set('n', '<leader>fl', function()
  if last_fff then
    return open_fff(last_fff, { resume = true })
  end
  builtin.resume(telescope_theme('Resume'))
end, { silent = true, noremap = true, desc = 'Get last search result' })

-- -- NEST JS
-- vim.keymap.set("n", "<leader>fn", function()
--   require('config.cores.telescope.custom.nest_js')({
--     search = vim.fn.input("Search nest_js: ")
--   })
-- end)

vim.keymap.set('n', '<leader>fa', function()
  builtin.find_files({
    prompt_title = 'APIs',
    find_command = { 'bfd', '--type', 'f', '--extension', 'http' },
  })
end, { silent = true, noremap = true, desc = 'List HTTP APIs' })

-- Select theme: picks for the currently active variant only, so an
-- asymmetric dark/light config (e.g. dark=tokyonight, light=catppuccin) is
-- preserved across single-side changes.
vim.keymap.set('n', '<leader>ct', function()
  local theme = require('config.theme')
  local cur = theme.current()
  vim.ui.select(theme.list(), {
    prompt = 'Theme for ' .. cur.variant .. ' mode',
    format_item = function(name)
      return name == cur[cur.variant] and (name .. '  (active)') or name
    end,
  }, function(choice)
    if not choice then
      return
    end
    theme.set({ [cur.variant] = choice })
  end)
end, { silent = true, noremap = true, desc = 'Choose theme' })
