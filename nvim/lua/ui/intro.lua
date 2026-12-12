-- Dashboard intro: the fish greeting's animation (terminals/fish/assets/louis_intro.py)
-- around the dashboard's own ASCII art, played in a snacks dashboard terminal section.
-- Nothing here waits on a process: frames are rendered in the background and used from
-- the next start on, so the dashboard never blocks on them.

local M = {}

local assets = vim.fn.expand('~/.dotfiles/terminals/fish/assets')
local generator = assets .. '/louis_intro.py'
local scales = { 1.5, 1.25, 1, 0.75, 0.5 } -- art sizes to try, largest first
local pick -- the session's tagline: drawn once, so a resize redraws the same text
local played, rendering = false, false
local base_width -- the dashboard's own width, before the intro widened it

local function cache_path(tagline, scale)
  return ('%s/louis_intro.%d.x%s.frames'):format(vim.fn.stdpath('cache'), tagline, scale)
end

-- The field's size, when the frames file is complete and was made for this text and art.
local function size(cache, key, newest)
  local stat = vim.uv.fs_stat(cache)
  if not stat or stat.mtime.sec < newest or not vim.uv.fs_stat(cache .. '.last') then
    return
  end
  local f = io.open(cache)
  if not f then
    return
  end
  local dims, text = f:read('l'), f:read('l')
  f:close()
  local width, height = (dims or ''):match('^(%d+) (%d+)$')
  if width and text == key then
    return tonumber(width), tonumber(height)
  end
end

-- Renders the missing frames files one after another, without blocking the editor.
-- Runs in libuv callbacks, so it uses no vim.fn or vim.api.
local function render(jobs, art_file)
  local job = table.remove(jobs)
  local L = io.open('/private/tmp/claude-501/s/513664700104/scratchpad/trace.txt', 'a')
  L:write(os.clock(), ' ', vim.uv.hrtime() / 1e9, ' start ', job and job.cache or 'none', '\n')
  if not job then
    return
  end
  local cmd = vim.list_extend({ 'python3', generator, '--scale=' .. job.scale, art_file }, job.lines)
  local ok = pcall(vim.system, cmd, { timeout = 10000 }, function(out)
    local L = io.open('/private/tmp/claude-501/s/513664700104/scratchpad/trace.txt', 'a')
    L:write(vim.uv.hrtime() / 1e9, ' done code=', out.code, ' sig=', out.signal, ' err=', out.stderr:sub(1, 200), '\n')
    if out.code ~= 0 then
      return -- no frames: the dashboard keeps its plain header
    end
    -- two header lines the player skips: the field's "width height" (the generator's stderr) and the key.
    -- Written aside and renamed, so no nvim ever plays a half-written file.
    local files = {
      { job.cache .. '.last', out.stdout:match('.*\f(.*)') }, -- the last frame on its own, for redraws
      { job.cache, out.stderr .. '\n' .. job.key .. '\n' .. out.stdout },
    }
    for _, file in ipairs(files) do
      local f = io.open(file[1] .. '.tmp', 'w')
      if not f then
        return
      end
      f:write(file[2])
      f:close()
      if not os.rename(file[1] .. '.tmp', file[1]) then
        return
      end
    end
    render(jobs, art_file)
  end)
  if not ok then
    return -- no python3
  end
end

---@param dashboard table the snacks dashboard; its width grows to the intro's
---@param art string ASCII art; a caption after a blank line is left out
---@param taglines string[][] three short lines each: one dim, two bright. One is drawn per session.
---@return table? section nil when no frames are ready yet
function M.section(dashboard, art, taglines)
  local generator_stat = vim.uv.fs_stat(generator)
  if not generator_stat then
    return
  end
  art = art:gsub('\n%s*\n.*$', '')
  pick = pick or math.random(#taglines)
  local v = vim.version()
  local version = ('Neovim %d.%d.%d'):format(v.major, v.minor, v.patch)
  local art_id = vim.fn.sha256(art):sub(1, 12)

  -- the dashboard window's size, not the editor's: a file tree beside it leaves less room
  local room = dashboard:size()
  base_width = base_width or dashboard.opts.width
  dashboard.opts.width = base_width

  local found, missing = nil, {}
  -- the session's tagline first; another one's frames beat no animation
  local order = { pick }
  for t = 1, #taglines do
    if t ~= pick then
      order[#order + 1] = t
    end
  end
  for _, scale in ipairs(scales) do
    for _, t in ipairs(order) do
      local lines = vim.list_extend(vim.deepcopy(taglines[t]), { version })
      local key = table.concat(lines, ' | ') .. ' | ' .. art_id
      local cache = cache_path(t, scale)
      local width, height = size(cache, key, generator_stat.mtime.sec)
      if not width then
        missing[#missing + 1] = { cache = cache, key = key, lines = lines, scale = scale }
      elseif not found and width <= room.width - 4 and height <= room.height - 6 then
        -- room to spare, so the art is never cut off at the window's edge
        found = { cache = cache, width = width, height = height }
      end
    end
  end

  if not rendering and #missing > 0 then
    rendering = true
    -- the session's own tagline is rendered first: jobs are taken from the end
    table.sort(missing, function(a, b)
      return (a.cache:find('%.' .. pick .. '%.x') and 1 or 0) < (b.cache:find('%.' .. pick .. '%.x') and 1 or 0)
    end)
    local art_file = vim.fn.stdpath('cache') .. '/louis_intro.art'
    vim.fn.writefile(vim.split(art, '\n'), art_file)
    render(missing, art_file)
  end
  if not found then
    return
  end

  dashboard.opts.width = math.max(base_width, found.width)
  -- snacks builds the sections again on every resize: animate once, then show the last frame.
  -- cat: a redraw must be instant, or the dashboard sits dark while a player starts
  local cmd = played and { 'cat', found.cache .. '.last' } or { 'python3', generator, '--play', found.cache }
  played = true
  return {
    section = 'terminal',
    cmd = cmd,
    height = found.height,
    width = found.width,
    ttl = 0, -- never cached: a cached run is replayed as its last frame, without the animation
  }
end

return M
