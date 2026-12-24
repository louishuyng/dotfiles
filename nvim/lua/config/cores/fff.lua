-- File and text search over an index held in memory, built in Rust. It drops in place of Telescope's
-- find_files and live_grep, so it borrows Telescope's keys, place and colours.
local ok, fff = pcall(require, 'fff')
if not ok then
  return
end

fff.setup({
  -- A picker opened in ~ would index every repo under it.
  enable_home_dir_scanning = false,
  layout = {
    anchor = 'bottom',
    width = 1,
    height = function(_, lines)
      return math.min(1, 18 / lines)
    end,
    prompt_position = 'top',
  },
  keymaps = {
    move_up = { '<Up>', '<C-p>', '<C-k>' },
    move_down = { '<Down>', '<C-n>', '<C-j>' },
    preview_scroll_up = { '<C-b>', '<C-u>' },
    preview_scroll_down = { '<C-f>', '<C-d>' },
  },
  hl = {
    normal = 'TelescopeResultsNormal',
    border = 'TelescopeResultsBorder',
    title = 'TelescopeResultsTitle',
    prompt = 'TelescopePromptPrefix',
    cursor = 'TelescopeSelection',
    matched = 'TelescopeMatching',
    grep_match = 'TelescopeMatching',
  },
})
