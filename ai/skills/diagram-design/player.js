(() => {
  const $ = id => document.getElementById(id)
  const data = JSON.parse($('data').textContent)
  const { graph } = data
  const stage = $('stage')
  const board = $('board')
  const pool = createPool($('blood'))
  const reduced = matchMedia('(prefers-reduced-motion: reduce)')
  const nodes = new Map([...board.querySelectorAll('.node')].map(box => [box.dataset.n, { box, rect: null }]))
  const cells = new Map()
  const edges = graph.edges.map(edge => ({ ...edge, tag: null, points: [], length: 0 }))
  const watched = Boolean(data.watch?.length)

  // One step, as shares of its length: the box writes its values, rests, then the blood leaves for the next box.
  const STEP_SECONDS = 3.4
  const WRITE = [0.08, 0.3]
  const REST = 0.5
  const LEAVE = 0.62
  const NARROW = 700
  const VIEW = 330

  let lang = data.defaultLanguage === 'en' ? 'en' : 'vi'
  let route = data.routes[0]
  let position = 0
  let goal = null
  let playing = false
  let frame = 0
  let lastTime = 0
  let shownStep = -1
  let view = 0
  let boardTall = 0
  let scroll = 0

  const tr = (vi, en) => lang === 'vi' ? vi : en
  const clamp = (v, low = 0, high = 1) => Math.max(low, Math.min(high, v))
  const seg = (v, from, to) => clamp((v - from) / (to - from))
  const ease = v => v * v * (3 - 2 * v)
  const end = () => route.steps.length - 1 + REST
  const changesAt = id => Object.entries(data.nodes[id].set ?? {})
    .map(([cell, change]) => ({ cell, value: change.value ?? change, from: change.from }))

  function make(tag, className, parent) {
    const element = document.createElement(tag)
    element.className = className
    parent.append(element)
    return element
  }

  function buildWatch() {
    for (const group of data.watch ?? []) {
      const column = make('div', 'group', $('watch'))
      const title = make('h2', '', column)
      for (const cell of group.cells) {
        const box = make('div', 'cell', column)
        const head = make('span', 'head', box)
        make('b', '', head).textContent = cell.label
        const note = make('span', 'note', head)
        const value = make('span', 'value', box)
        cells.set(cell.id, { box, value, was: make('span', 'was', box), note, words: cell.note, start: cell.start ?? '', group, rect: null })
      }
      group.title = title
    }
    $('watch').hidden = !watched
    stage.classList.toggle('watched', watched)
  }

  // ── Layout ──

  function slotCentres(row, size) {
    const share = slot => slot.id === undefined ? 0.45 : 1
    const total = row.reduce((sum, slot) => sum + share(slot), 0)
    let used = 0
    return row.map(slot => {
      const width = size * share(slot) / total
      used += width
      return { slot, centre: used - width / 2, width }
    })
  }

  function placeNodes() {
    const across = graph.direction === 'LR' && !watched && stage.clientWidth >= 780
    board.classList.toggle('wide', across)
    const count = graph.rows.length
    const narrow = stage.clientWidth < NARROW
    const width = board.clientWidth
    const most = Math.max(...graph.rows.map(row => row.length))
    const height = 56
    const gap = narrow ? 48 : clamp((640 - count * height) / Math.max(1, count - 1), 44, 84)
    const tall = across ? Math.max(200, most * 116) : count * height + (count - 1) * gap + 24
    const rows = graph.rows.map(row => slotCentres(row, across ? tall : width))
    const slots = rows.flat().filter(({ slot }) => slot.id !== undefined)
    const tagWidth = Math.max(0, ...edges.map(edge => edge.label.length * 9 + 24))
    const box = across
      ? Math.min(200, (width - (count - 1) * Math.max(56, tagWidth) - 8) / count)
      : Math.min(250, ...slots.map(slot => slot.width - 14))
    const mainOf = index => across
      ? 4 + box / 2 + index * (width - box - 8) / Math.max(1, count - 1)
      : 12 + height / 2 + index * (height + gap)
    const vias = new Map()
    rows.forEach((row, index) => {
      for (const { slot, centre } of row) {
        const [x, y] = across ? [mainOf(index), centre] : [centre, mainOf(index)]
        if (slot.id === undefined) {
          vias.set(slot.edge, [...(vias.get(slot.edge) ?? []), [x, y]])
          continue
        }
        const node = nodes.get(slot.id)
        node.rect = { x: x - box / 2, y: y - height / 2, w: box, h: height }
        Object.assign(node.box.style, { left: node.rect.x + 'px', width: box + 'px', height: height + 'px' })
      }
    })
    view = narrow ? Math.min(tall, VIEW) : tall
    boardTall = tall
    board.style.height = view + 'px'
    routeEdges(vias, across)
  }

  function routeEdges(vias, across) {
    const [main, cross] = across ? ['x', 'y'] : ['y', 'x']
    const size = across ? { main: 'w', cross: 'h' } : { main: 'h', cross: 'w' }
    const middle = (rect, axis) => rect[axis] + rect[axis === 'x' ? 'w' : 'h'] / 2
    const ends = []
    edges.forEach((edge, index) => {
      const from = nodes.get(edge.from).rect
      const to = nodes.get(edge.to).rect
      const forward = from[main] < to[main]
      const via = vias.get(index) ?? []
      edge.via = forward ? via : [...via].reverse()
      const pointCross = point => point[across ? 1 : 0]
      ends.push({ edge, key: 'start', id: edge.from, rect: from, far: forward, towards: edge.via.length ? pointCross(edge.via[0]) : middle(to, cross) })
      ends.push({ edge, key: 'stop', id: edge.to, rect: to, far: !forward, towards: edge.via.length ? pointCross(edge.via.at(-1)) : middle(from, cross) })
    })
    for (const group of Map.groupBy(ends, end => end.id + end.far).values()) {
      group.sort((a, b) => a.towards - b.towards)
      group.forEach((end, index) => {
        const spread = Math.min(end.rect[size.cross] * 0.5, 120)
        const offset = group.length > 1 ? (index / (group.length - 1) - 0.5) * spread : 0
        const at = { [cross]: middle(end.rect, cross) + offset, [main]: end.rect[main] + (end.far ? end.rect[size.main] : 0) }
        end.edge[end.key] = [at.x, at.y]
      })
    }
    for (const edge of edges) {
      edge.points = [edge.start, ...edge.via, edge.stop]
      edge.length = lengthOf(edge.points)
      placeTag(edge, across)
    }
  }

  function placeTag(edge, across) {
    if (!edge.label) return
    edge.tag ??= make('span', 'tag', board)
    edge.tag.textContent = edge.label
    const [[x0, y0], [x1, y1]] = edge.points
    const side = across ? 0 : x1 < x0 - 4 ? -1 : 1
    const rise = across ? (y1 < y0 - 4 ? -24 : 24) : 0
    edge.tag.style.left = (x0 + x1) / 2 + side * (edge.tag.offsetWidth / 2 + 14) + 'px'
    edge.tag.middle = (y0 + y1) / 2 + rise
  }

  function measure() {
    placeNodes()
    fitCaption()
    const origin = stage.getBoundingClientRect()
    const shift = board.getBoundingClientRect()
    board.shift = [shift.left - origin.left, shift.top - origin.top]
    for (const cell of cells.values()) {
      const rect = cell.box.getBoundingClientRect()
      cell.rect = { x: rect.left - origin.left, y: rect.top - origin.top, w: rect.width, h: rect.height }
    }
    pool.resize(origin.width, origin.height)
    draw()
  }

  // The longest caption sets the height, so nothing below it moves between steps.
  function fitCaption() {
    const caption = $('caption')
    const now = $('description').textContent
    caption.style.minHeight = ''
    let tallest = 0
    for (const node of Object.values(data.nodes)) {
      $('description').textContent = node[lang]
      tallest = Math.max(tallest, caption.offsetHeight)
    }
    $('description').textContent = now
    caption.style.minHeight = tallest + 'px'
  }

  // ── Drawing ──

  const lengthOf = points => points.slice(1).reduce((sum, [x, y], i) => sum + Math.hypot(x - points[i][0], y - points[i][1]), 0)
  const lump = (distance, wide) => Math.exp(-((distance / wide) ** 2))

  // radius(distance) is the thickness that far along; the vein is drawn up to `reach`.
  function vein(points, reach, radius) {
    let used = 0
    for (let i = 1; i < points.length && used < reach; i++) {
      const [x0, y0] = points[i - 1]
      const long = Math.hypot(points[i][0] - x0, points[i][1] - y0)
      const share = Math.min(1, (reach - used) / long)
      const start = used
      pool.line(x0, y0, x0 + (points[i][0] - x0) * share, y0 + (points[i][1] - y0) * share, u => radius(start + u * long * share))
      used += long
    }
  }

  function flowing(points, progress, time) {
    const long = lengthOf(points)
    const front = long * progress
    const beat = distance => {
      const way = (((distance / 150 - time * 0.55) % 1) + 1) % 1
      return 1.9 * lump(way - 0.5, 0.13)
    }
    const head = progress < 1 ? 1 : 0
    vein(points, front, distance => 3.1 + beat(distance) + head * 6 * lump(front - distance - 6, 17))
    pool.ball(...points[0], 6)
    if (progress >= 1) pool.ball(...points.at(-1), 6)
  }

  function strokeEdge(edge, other) {
    const { context } = pool
    const [x, y] = edge.points.at(-1)
    const [px, py] = edge.points.at(-2)
    const angle = Math.atan2(y - py, x - px)
    context.strokeStyle = context.fillStyle = other ? '#b0637b' : '#686868'
    context.lineWidth = 1.5
    context.setLineDash(other ? [5, 5] : [])
    context.beginPath()
    edge.points.forEach(([a, b], i) => i ? context.lineTo(a, b) : context.moveTo(a, b))
    context.stroke()
    context.setLineDash([])
    context.beginPath()
    context.moveTo(x, y)
    for (const turn of [-0.42, 0.42]) context.lineTo(x - 10 * Math.cos(angle + turn), y - 10 * Math.sin(angle + turn))
    context.fill()
  }

  function fill(rect, level, time) {
    if (level <= 0) return
    const surface = rect.y + rect.h * (1 - level) - 6 * level
    const swell = 2.4 * Math.sin(Math.PI * level)
    pool.tank(rect.x, rect.y, rect.w, rect.h, x => surface + swell * Math.sin(x * 0.07 + time * 6))
  }

  function writeVein(change, node) {
    const target = cells.get(change.cell).rect
    const source = change.from ? cells.get(change.from).rect : null
    if (!source) {
      if (stage.clientWidth < NARROW) return null
      return [[node.x + node.w, node.y + node.h / 2], [target.x, target.y + target.h / 2]]
    }
    const side = Math.sign(target.x - source.x)
    const edgeOf = (rect, right) => [right ? rect.x + rect.w : rect.x, rect.y + rect.h / 2]
    if (side) return [edgeOf(source, side > 0), edgeOf(target, side < 0)]
    const bulge = [source.x + source.w + 22, (source.y + target.y + source.h) / 2]
    return [edgeOf(source, true), bulge, edgeOf(target, true)]
  }

  function readCells(step, part) {
    const now = new Map([...cells].map(([id, cell]) => [id, { value: cell.start, was: '', level: 0 }]))
    route.steps.slice(0, step + 1).forEach((id, index) => {
      if (index === step && part < WRITE[1]) return
      for (const { cell, value } of changesAt(id)) {
        const state = now.get(cell)
        state.was = state.value === value ? '' : state.value
        state.value = value
        state.level = index === step ? seg(part, WRITE[1] - 0.02, WRITE[1] + 0.07) * (1 - seg(part, 0.66, 0.92)) : 0
      }
    })
    return now
  }

  // In a narrow window the board shows part of the way and follows the blood.
  function scrollAt(step, travel) {
    const spot = index => {
      const [from, to] = [index, Math.min(index + 1, route.steps.length - 1)].map(i => nodes.get(route.steps[i]).rect)
      return clamp((from.y + to.y + to.h) / 2 - view / 2, 0, boardTall - view)
    }
    const from = spot(step)
    return from + (step < route.steps.length - 1 ? spot(step + 1) - from : 0) * travel
  }

  function showState(element, state, wet) {
    element.dataset.state = state
    element.classList.toggle('wet', wet)
  }

  function draw() {
    const steps = route.steps
    const step = Math.min(steps.length - 1, Math.floor(position))
    const part = position - step
    const time = position * STEP_SECONDS
    const travel = ease(seg(part, LEAVE, 0.98))
    const states = readCells(step, part)
    const { context } = pool
    if (step !== shownStep) describe(step)

    context.clearRect(0, 0, stage.clientWidth, stage.clientHeight)
    pool.empty()
    context.save()

    const levels = new Map()
    steps.forEach((id, index) => {
      if (index === step) levels.set(id, seg(part, index ? -0.01 : -0.2, 0.09) * (1 - seg(part, LEAVE, 0.86)))
    })
    scroll = scrollAt(step, travel)
    const dx = board.shift[0]
    const dy = board.shift[1] - scroll
    const dry = []
    for (const [id, { box, rect }] of nodes) {
      const index = steps.indexOf(id)
      const level = levels.get(id) ?? 0
      const moved = { ...rect, x: rect.x + dx, y: rect.y + dy }
      box.style.top = rect.y - scroll + 'px'
      showState(box, index < 0 ? 'other' : index < step ? 'past' : index === step ? 'active' : 'future', level > 0.8)
      fill(moved, level, time)
      if (level <= 0) dry.push(moved)
    }
    for (const [id, cell] of cells) {
      const state = states.get(id)
      cell.value.textContent = state.value || '·'
      cell.was.textContent = state.was ? tr('trước: ', 'was ') + state.was : ''
      showState(cell.box, state.was || state.value !== cell.start ? 'past' : 'future', state.level > 0.8)
      if (state.level <= 0) dry.push(cell.rect)
    }

    // The board may hide a part of the graph; the cells above it stay.
    const top = board.shift[1]
    context.save()
    context.beginPath()
    context.rect(0, top, stage.clientWidth, view)
    context.clip()
    for (const edge of edges) {
      const index = steps.indexOf(edge.from)
      const onRoute = index >= 0 && steps[index + 1] === edge.to
      const progress = !onRoute || index > step ? 0 : index < step ? 1 : travel
      const points = edge.points.map(([x, y]) => [x + dx, y + dy])
      if (progress < 1) strokeEdge({ points }, !onRoute)
      if (progress > 0) flowing(points, progress, time)
      if (edge.tag) {
        edge.tag.style.top = edge.tag.middle - scroll + 'px'
        edge.tag.dataset.state = onRoute ? '' : 'other'
      }
    }

    context.restore()
    if (view < boardTall) pool.keepBand(top, top + view)
    for (const [id, cell] of cells) fill(cell.rect, states.get(id).level, time)

    const writing = ease(seg(part, ...WRITE))
    const fading = seg(part, 0.66, 0.9)
    if (writing > 0 && fading < 1) {
      const { rect } = nodes.get(steps[step])
      for (const change of changesAt(steps[step])) {
        const points = writeVein(change, { ...rect, x: rect.x + dx, y: rect.y + dy })
        if (!points) continue
        const long = lengthOf(points)
        const thin = 1 - fading
        vein(points, long * writing, distance => (2.4 + (writing < 1 ? 5.5 * lump(long * writing - distance - 6, 15) : 0)) * thin)
      }
    }

    // Veins pass under dry boxes and melt into wet ones.
    context.beginPath()
    context.rect(0, 0, stage.clientWidth, stage.clientHeight)
    for (const { x, y, w, h } of dry) context.rect(x, y, w, h)
    context.clip('evenodd')
    pool.paint((x, y) => 1.1 * Math.sin(x * 0.05 + y * 0.04 - time * 2))
    context.restore()
    $('timeline').value = Math.round(position / end() * 1000)
  }

  function describe(step) {
    shownStep = step
    const id = route.steps[step]
    $('step').textContent = step + 1 + '/' + route.steps.length
    $('description').textContent = data.nodes[id][lang]
    for (const [key, { box }] of nodes) box.setAttribute('aria-pressed', String(key === id))
    $('prev').disabled = step === 0
    $('next').disabled = step === route.steps.length - 1
  }

  // ── Playing ──

  function tick(now) {
    frame = 0
    const seconds = Math.min(0.05, Math.max(0, now - lastTime) / 1000) * Number($('speed').value)
    lastTime = now
    const target = goal ?? end()
    // Going back is a rewind, so it may run faster than the step it undoes.
    const direction = target < position ? -2.5 : 1
    position += direction * seconds / STEP_SECONDS
    if ((direction > 0 && position >= target) || (direction < 0 && position <= target)) {
      position = target
      stop()
    }
    draw()
    if (playing) frame = requestAnimationFrame(tick)
  }

  function start(target = null) {
    goal = target
    playing = true
    lastTime = performance.now()
    if (!frame) frame = requestAnimationFrame(tick)
    nameButtons()
  }

  function stop() {
    cancelAnimationFrame(frame)
    frame = 0
    playing = false
    goal = null
    nameButtons()
  }

  function jump(value) {
    stop()
    position = clamp(value, 0, end())
    draw()
  }

  function go(step) {
    const target = clamp(step, 0, route.steps.length - 1) + REST
    if (reduced.matches) jump(target)
    else start(target)
  }

  function nameButtons() {
    $('play').textContent = playing ? tr('Tạm dừng', 'Pause') : position >= end() ? tr('Phát lại', 'Replay') : tr('Phát', 'Play')
  }

  function pickRoute(next) {
    route = next
    shownStep = -1
    translate()
    if (reduced.matches) {
      jump(REST)
      return
    }
    position = 0
    draw()
    start()
  }

  function translate() {
    document.documentElement.lang = lang
    document.title = $('title').textContent = data.title[lang]
    $('language').textContent = tr('EN', 'VI')
    $('active').textContent = tr('Hiện tại', 'Active')
    $('past').textContent = tr('Đã qua', 'Visited')
    $('other').textContent = tr('Nhánh khác', 'Alternative')
    $('other').hidden = data.routes.length < 2
    for (const group of data.watch ?? []) group.title.textContent = group[lang]
    for (const cell of cells.values()) cell.note.textContent = cell.words?.[lang] ?? ''
    $('routes').replaceChildren(...data.routes.map(item => {
      const button = document.createElement('button')
      button.textContent = item[lang]
      button.setAttribute('aria-pressed', String(item === route))
      button.onclick = () => pickRoute(item)
      return button
    }))
    shownStep = -1
    nameButtons()
  }

  for (const [id, { box }] of nodes) {
    box.onclick = () => {
      if (!route.steps.includes(id)) {
        route = data.routes.find(item => item.steps.includes(id))
        translate()
      }
      jump(route.steps.indexOf(id) + REST)
    }
  }
  buildWatch()
  $('source').textContent = data.mermaid
  $('language').onclick = () => {
    lang = tr('en', 'vi')
    translate()
    measure()
  }
  $('play').onclick = () => {
    if (playing) {
      stop()
      return
    }
    if (position >= end()) position = 0
    start()
  }
  $('next').onclick = () => go(Math.floor(position) + 1)
  $('prev').onclick = () => go(Math.floor(position) - 1)
  $('timeline').oninput = () => jump(Number($('timeline').value) / 1000 * end())
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) stop()
  })
  translate()
  measure()
  new ResizeObserver(measure).observe(stage.parentElement)
  document.fonts.ready.then(measure)
  if (reduced.matches) {
    jump(REST)
    return
  }
  const seen = new IntersectionObserver(entries => {
    if (!entries.at(-1).isIntersecting) return
    seen.disconnect()
    if (position === 0) start()
  }, { threshold: 0.2 })
  seen.observe(stage)
})()
