(() => {
  const $ = id => document.getElementById(id)
  const data = JSON.parse($('data').textContent)
  const reduced = matchMedia('(prefers-reduced-motion: reduce)')
  const ICONS = { ok: 'M7.5 12.5l3 3 6-6.5', mid: 'M8 12h8', bad: 'M8.5 8.5l7 7m0-7l-7 7' }
  const RANK = { bad: 0, mid: 1, ok: 2 }
  const hasFlow = Boolean(data.nodes)

  // Seconds of one step: the vein reaches the box, then fills or drains it.
  const VEIN = 0.7
  const EFFECT = 0.5
  const PAUSE = 0.3
  const LATER = 2.2

  let lang = data.defaultLanguage === 'en' ? 'en' : 'vi'
  let base = (data.options.find(option => option.first) ?? data.options[0]).id
  let paths = []

  const tr = (vi, en) => lang === 'vi' ? vi : en
  const levelName = level => ({ ok: tr('Được', 'Good'), mid: tr('Tạm', 'Fair'), bad: tr('Kém', 'Poor') })[level]
  const clamp = v => Math.max(0, Math.min(1, v))
  const seg = (v, from, to) => clamp((v - from) / (to - from))
  const ease = v => v * v * (3 - 2 * v)

  function make(tag, className, ...children) {
    const element = document.createElement(tag)
    if (className) element.className = className
    element.append(...children)
    return element
  }

  function mark(level) {
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg')
    svg.setAttribute('class', 'mark ' + level)
    svg.setAttribute('viewBox', '0 0 24 24')
    svg.setAttribute('role', 'img')
    svg.setAttribute('aria-label', levelName(level))
    svg.innerHTML = `<circle cx="12" cy="12" r="9.5"/><path d="${ICONS[level]}"/>`
    return svg
  }

  // ── The path of one option ──

  function timeline(steps) {
    let now = 0.5
    let reply = 0
    const moves = steps.map((step, index) => {
      const start = now + (step.later ? LATER : index ? PAUSE : 0)
      now = start + VEIN + EFFECT
      if (step.reply) reply = now
      return { ...step, start, wet: start + VEIN, stop: now }
    })
    return { moves, reply: reply || now, end: now + 0.3 }
  }

  function levelAt(moves, caller, id, time) {
    if (id === caller) return seg(time, 0, 0.5)
    const own = moves.filter(move => move.to === id)
    return own.reduce((level, move) => {
      const part = seg(time, move.wet, move.stop)
      return level + ((move.drains ? 0 : 1) - level) * part
    }, own[0]?.drains ? 1 : 0)
  }

  function createPath(steps, path) {
    const { moves, reply, end } = timeline(steps)
    const caller = steps[0].from
    const canvas = document.createElement('canvas')
    canvas.setAttribute('aria-hidden', 'true')
    const boxes = new Map(Object.entries(data.nodes).map(([id, node]) => {
      const element = make('div', 'box', make('b', '', node.label))
      element.style.setProperty('--x', node.x)
      element.style.setProperty('--y', node.y)
      return [id, { element, x: 0, y: 0, w: 0, h: 0 }]
    }))
    const state = make('span', 'state')
    boxes.get(caller).element.append(state)
    path.append(...[...boxes.values()].map(box => box.element), canvas)
    const pool = createPool(canvas)
    let time = end
    let frame = 0

    function ends(move) {
      const [a, b] = [boxes.get(move.from), boxes.get(move.to)]
      if (Math.abs(a.x - b.x) < a.w) {
        const down = b.y > a.y
        return [a.x + a.w / 2, down ? a.y + a.h : a.y, b.x + b.w / 2, down ? b.y : b.y + b.h]
      }
      const right = b.x > a.x
      return [right ? a.x + a.w : a.x, a.y + a.h / 2 + 8 * Math.sign(b.y - a.y), right ? b.x : b.x + b.w, b.y + b.h / 2]
    }

    function draw() {
      const { context } = pool
      context.clearRect(0, 0, path.clientWidth, path.clientHeight)
      pool.empty()
      context.strokeStyle = '#686868'
      context.lineWidth = 1.5
      for (const move of moves) {
        const [x0, y0, x1, y1] = ends(move)
        const part = ease(seg(time, move.start, move.wet))
        if (part < 1) {
          context.beginPath()
          context.moveTo(x0, y0)
          context.lineTo(x1, y1)
          context.stroke()
        }
        const head = part < 1 ? 4 : 0
        if (part > 0) pool.line(x0, y0, x0 + (x1 - x0) * part, y0 + (y1 - y0) * part, u => 2.8 + head * Math.exp(-(((1 - u) * 5) ** 2)))
      }
      for (const [id, box] of boxes) {
        const level = levelAt(moves, caller, id, time)
        if (level > 0) {
          const surface = box.y + box.h * (1 - level) - 6 * level
          const swell = 2.4 * Math.sin(Math.PI * level)
          pool.tank(box.x, box.y, box.w, box.h, x => surface + swell * Math.sin(x * 0.07 + time * 6))
        }
        box.element.classList.toggle('wet', level > 0.7)
        box.element.classList.toggle('void', level === 0 && moves.some(move => move.to === id && move.drains))
      }
      pool.paint((x, y) => 1.1 * Math.sin(x * 0.05 + y * 0.04 - time * 2))
      const done = time >= reply
      state.textContent = done ? tr('đã xong', 'done') : tr('đang chờ', 'waiting')
      state.classList.toggle('done', done)
    }

    function measure() {
      const origin = path.getBoundingClientRect()
      if (!origin.width) return
      for (const box of boxes.values()) {
        const rect = box.element.getBoundingClientRect()
        Object.assign(box, { x: rect.left - origin.left, y: rect.top - origin.top, w: rect.width, h: rect.height })
      }
      pool.resize(origin.width, origin.height)
      draw()
    }

    function play() {
      cancelAnimationFrame(frame)
      time = reduced.matches ? end : 0
      draw()
      let last = performance.now()
      const tick = now => {
        time = Math.min(end, time + Math.min(0.05, Math.max(0, now - last) / 1000))
        last = now
        draw()
        if (time < end) frame = requestAnimationFrame(tick)
      }
      if (time < end) frame = requestAnimationFrame(tick)
    }

    const sizes = new ResizeObserver(measure)
    sizes.observe(path)
    return { play, stop() { cancelAnimationFrame(frame); sizes.disconnect() } }
  }

  // ── The options, side by side like plans on a price list ──

  function optionCard(option) {
    const card = make('article', option.first ? 'option first' : 'option',
      make('div', '', make('span', 'badge', option.first ? tr('Nên thử trước', 'Try this first') : ''), make('h3', '', option.name)),
      make('p', 'quiet', option.fit[lang]),
      make('div', 'price', tr('Cái giá phải trả', 'What it costs you'), make('strong', '', option.price[lang]), option.why[lang]))
    if (hasFlow) {
      const path = make('div', 'path')
      const steps = make('p', 'steps')
      option.steps.forEach((step, index) => steps.append(make('b', '', String(index + 1)), ` ${step[lang]} `))
      card.append(make('div', '', path, steps))
      paths.push(createPath(option.steps, path))
    }
    card.append(make('ul', 'points', ...option.points.map(point => make('li', '', mark(point.level), make('span', '', point[lang])))))
    if (hasFlow) {
      const { play } = paths.at(-1)
      const button = make('button', '', tr('Chạy thử', 'Run it'))
      button.setAttribute('aria-label', `${button.textContent}: ${option.name}`)
      button.onclick = play
      card.append(button)
    }
    return card
  }

  function showOptions() {
    paths.forEach(path => path.stop())
    paths = []
    $('options').style.setProperty('--count', data.options.length)
    $('options').style.setProperty('--rows', hasFlow ? 6 : 4)
    $('options').replaceChildren(...data.options.map(optionCard))
  }

  // ── The differences from the option in use ──

  function cell(tag, role, className, ...children) {
    const element = make(tag, className, ...children)
    element.setAttribute('role', role)
    if (tag === 'th') element.scope = role === 'rowheader' ? 'row' : 'col'
    return element
  }

  function row(...cells) {
    const element = make('tr', '', ...cells)
    element.setAttribute('role', 'row')
    return element
  }

  function group(tag, ...rows) {
    const element = make(tag, '', ...rows)
    element.setAttribute('role', 'rowgroup')
    return element
  }

  function named(option, element) {
    element.dataset.name = option.name
    return element
  }

  function headCell(option) {
    const chosen = option.id === base
    const button = make('button', '', make('b', '', option.name), make('small', '', chosen ? tr('đang dùng', 'in use') : tr('đặt làm mốc', 'compare from here')))
    button.dataset.base = option.id
    button.setAttribute('aria-pressed', String(chosen))
    return cell('th', 'columnheader', '', button)
  }

  function showTable() {
    const tally = new Map(data.options.map(option => [option.id, { up: 0, down: 0 }]))
    const rows = data.criteria.map(item => {
      const mine = item.cells[base]
      const cells = data.options.map(option => {
        const { level, [lang]: words } = item.cells[option.id]
        if (option.id === base) return named(option, cell('td', 'cell', 'base', words))
        const gap = Math.sign(RANK[level] - RANK[mine.level])
        const [tone, verdict] = [['down', tr('↓ Kém hơn', '↓ Worse')], ['even', tr('= Ngang', '= Same')], ['up', tr('↑ Hơn', '↑ Better')]][gap + 1]
        if (gap) tally.get(option.id)[tone]++
        return named(option, cell('td', 'cell', tone, make('b', '', verdict), make('span', '', words)))
      })
      const same = data.options.every(({ id }) => item.cells[id].level === mine.level && item.cells[id][lang] === mine[lang])
      return $('hide').checked && same ? null : row(cell('th', 'rowheader', '', item[lang]), ...cells)
    })
    const totals = data.options.map(option => {
      if (option.id === base) return named(option, cell('td', 'cell', 'base', tr('Mốc so sánh', 'Baseline')))
      const { up, down } = tally.get(option.id)
      return named(option, cell('td', 'cell', '', make('span', 'total', make('i', 'up', String(up)), tr(' hơn', ' better')), make('span', 'total', make('i', 'down', String(down)), tr(' kém', ' worse'))))
    })
    $('table').replaceChildren(
      group('thead', row(cell('th', 'columnheader', '', tr('Tiêu chí', 'Criterion')), ...data.options.map(headCell))),
      group('tbody', ...rows.filter(Boolean)),
      group('tfoot', row(cell('th', 'rowheader', '', tr('Nếu đổi sang', 'If you switch')), ...totals)))
  }

  function translate() {
    document.documentElement.lang = lang
    document.title = $('title').textContent = data.title[lang]
    $('language').textContent = tr('EN', 'VI')
    $('note').textContent = tr('Nhịp chạy chỉ minh hoạ thứ tự, không phải số đo.', 'The run shows the order of the steps, not measured time.')
    $('note').hidden = !hasFlow
    $('detail').textContent = tr('Đổi sang thì được gì, mất gì', 'What you gain and lose by switching')
    $('hint').textContent = tr('Bấm vào cách đang dùng để đặt làm mốc.', 'Pick the option you use now as the baseline.')
    $('hide-label').textContent = tr('Ẩn dòng giống nhau', 'Hide identical rows')
    showOptions()
    showTable()
  }

  $('language').onclick = () => {
    lang = tr('en', 'vi')
    translate()
  }
  $('hide').onchange = showTable
  $('table').onclick = event => {
    const button = event.target.closest('[data-base]')
    if (!button) return
    base = button.dataset.base
    showTable()
    $('table').querySelector('[aria-pressed=true]').focus()
  }
  translate()
  if (!hasFlow || reduced.matches) return
  const seen = new IntersectionObserver(entries => {
    if (!entries.at(-1).isIntersecting) return
    seen.disconnect()
    paths.forEach(path => path.play())
  }, { threshold: 0.5 })
  seen.observe(document.querySelector('.path'))
})()
