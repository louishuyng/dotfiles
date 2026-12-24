(() => {
  const $ = id => document.getElementById(id)
  const data = JSON.parse($('data').textContent)
  const svg = $('graph')
  const ns = svg.namespaceURI
  const nodes = new Map([...svg.querySelectorAll('[data-n]')].map(g => [g.dataset.n, g]))
  const edges = [...svg.querySelectorAll('.edge')]
  const full = svg.getAttribute('viewBox').split(' ').map(Number)
  const reduced = matchMedia('(prefers-reduced-motion: reduce)')
  const pulse = document.createElementNS(ns, 'circle')
  pulse.id = 'pulse'
  pulse.setAttribute('r', 5)
  pulse.setAttribute('visibility', 'hidden')
  const tail = document.createElementNS(ns, 'polyline')
  tail.id = 'tail'
  tail.setAttribute('visibility', 'hidden')
  svg.append(tail, pulse)

  let lang = data.defaultLanguage === 'en' ? 'en' : 'vi'
  let route = data.routes[0]
  let position = 0
  let step = -1
  let currentEdge
  let playing = false
  let frame
  let lastTime
  let startBox = full
  let endBox = full
  const tr = (vi, en) => lang === 'vi' ? vi : en
  const stepSeconds = 2.3
  const tailLength = 28
  const spring = (seconds, omega) => seconds <= 0 ? 0 : 1 - (1 + omega * seconds) * Math.exp(-omega * seconds)

  function setupNode(g, id) {
    const text = g.querySelector('text')
    const icon = document.createElementNS(ns, 'path')
    icon.setAttribute('class', 'icon')
    icon.setAttribute('d', data.icons[data.nodes[id].icon])
    const x = Number(text.getAttribute('x'))
    const y = Number(text.getAttribute('y'))
    const rect = g.querySelector('rect')
    if (rect) {
      icon.setAttribute('transform', 'translate(' + (Number(rect.getAttribute('x')) + 5) + ' ' + (y - 7.5) + ') scale(.625)')
      text.setAttribute('x', x + 8)
    } else {
      icon.setAttribute('transform', 'translate(' + (x - 7.5) + ' ' + (y - 23) + ') scale(.625)')
      text.setAttribute('y', y + 5)
    }
    g.append(icon)
    g.setAttribute('tabindex', '0')
    g.setAttribute('role', 'button')
    g.setAttribute('aria-label', text.textContent)
    g.onclick = () => {
      if (!route.steps.includes(id)) route = data.routes.find(r => r.steps.includes(id))
      seek(route.steps.indexOf(id))
      translate()
    }
    g.onkeydown = event => {
      if (event.key === 'Enter' || event.key === ' ') {
        event.preventDefault()
        g.onclick()
      }
    }
  }

  function cameraBox(index) {
    if (!$('camera').checked || index <= 0) return full
    const boxes = route.steps.slice(index, index + 2).map(id => nodes.get(id).getBBox())
    const x = Math.min(...boxes.map(b => b.x)) - 14
    const y = Math.min(...boxes.map(b => b.y)) - 18
    const right = Math.max(...boxes.map(b => b.x + b.width)) + 14
    const bottom = Math.max(...boxes.map(b => b.y + b.height)) + 18
    const width = Math.max(full[2] * .6, right - x)
    const height = Math.max(full[3] * .6, bottom - y)
    return [(x + right - width) / 2, (y + bottom - height) / 2, width, height]
  }

  function highlight(index) {
    const ids = route.steps
    step = index
    startBox = cameraBox(index - 1)
    endBox = cameraBox(index)
    currentEdge = null
    for (const [id, g] of nodes) {
      const i = ids.indexOf(id)
      g.dataset.state = i < 0 ? 'other' : i === step ? 'active' : i < step ? 'past' : 'future'
      g.setAttribute('aria-pressed', String(i === step))
    }
    for (const edge of edges) {
      const i = ids.indexOf(edge.dataset.from)
      const onRoute = i >= 0 && ids[i + 1] === edge.dataset.to
      edge.dataset.state = !onRoute ? 'other' : i < step ? 'past' : i === step ? 'active' : 'future'
      if (onRoute && i === step) currentEdge = edge
    }
    if (currentEdge) tail.setAttribute('points', currentEdge.getAttribute('points'))
    $('step').textContent = (index + 1) + '/' + ids.length
    $('description').textContent = data.nodes[ids[index]][lang]
    $('prev').disabled = step === 0
    $('next').disabled = step === ids.length - 1
  }

  function draw() {
    const index = Math.min(route.steps.length - 1, Math.floor(position))
    if (index !== step) highlight(index)
    const part = position - index
    const seconds = part * stepSeconds / Number($('speed').value)
    const ease = playing ? spring(seconds, 7) : 1
    svg.setAttribute('viewBox', endBox.map((v, i) => startBox[i] + (v - startBox[i]) * ease).join(' '))
    const moving = currentEdge && (!reduced.matches || $('camera').checked)
    pulse.setAttribute('visibility', moving ? 'visible' : 'hidden')
    tail.setAttribute('visibility', moving ? 'visible' : 'hidden')
    if (moving) {
      const length = currentEdge.getTotalLength()
      const travelled = length * spring(seconds - .2, 4.5)
      const p = currentEdge.getPointAtLength(travelled)
      pulse.setAttribute('cx', p.x)
      pulse.setAttribute('cy', p.y)
      const trail = Math.min(travelled, tailLength)
      tail.setAttribute('stroke-dasharray', trail + ' ' + length)
      tail.setAttribute('stroke-dashoffset', trail - travelled)
    }
    $('timeline').value = Math.round(position / route.steps.length * 1000)
  }

  function tick(now) {
    if (!playing) return
    position += Math.max(0, now - lastTime) * Number($('speed').value) / (stepSeconds * 1000)
    lastTime = now
    if (position >= route.steps.length) {
      if (!$('repeat').checked) return seek(route.steps.length)
      position = 0
    }
    draw()
    frame = requestAnimationFrame(tick)
  }

  function toggle(on) {
    cancelAnimationFrame(frame)
    playing = on
    if (on) {
      if (position >= route.steps.length) position = 0
      lastTime = performance.now()
      frame = requestAnimationFrame(tick)
    }
    $('play').textContent = playing ? tr('Tạm dừng', 'Pause') : tr('Phát', 'Play')
  }

  function seek(value) {
    toggle(false)
    position = Math.max(0, Math.min(route.steps.length, value))
    step = -1
    draw()
  }

  function translate() {
    document.documentElement.lang = lang
    document.title = $('title').textContent = data.title[lang]
    $('language').textContent = tr('EN', 'VI')
    $('active').textContent = tr('Hiện tại', 'Active')
    $('past').textContent = tr('Đã qua', 'Visited')
    $('other').textContent = tr('Nhánh khác', 'Alternative')
    $('follow').textContent = tr('Theo bước', 'Follow step')
    $('loop').textContent = tr('Lặp lại', 'Loop')
    $('play').textContent = playing ? tr('Tạm dừng', 'Pause') : tr('Phát', 'Play')
    $('routes').replaceChildren(...data.routes.map(item => {
      const button = document.createElement('button')
      button.textContent = item[lang]
      button.setAttribute('aria-pressed', String(item === route))
      button.onclick = () => {
        route = item
        position = 0
        translate()
      }
      return button
    }))
    step = -1
    draw()
  }

  nodes.forEach(setupNode)
  edges.forEach((edge, i) => {
    const marker = svg.querySelector('#arrowhead').cloneNode(true)
    marker.id = 'arrow-' + i
    const head = marker.querySelector('polygon')
    head.setAttribute('fill', 'context-stroke')
    head.setAttribute('stroke', 'context-stroke')
    svg.querySelector('defs').append(marker)
    edge.setAttribute('marker-end', 'url(#' + marker.id + ')')
  })
  $('source').textContent = data.mermaid
  $('language').onclick = () => {
    lang = tr('en', 'vi')
    translate()
  }
  $('play').onclick = () => toggle(!playing)
  $('next').onclick = () => seek(step + 1)
  $('prev').onclick = () => seek(step - 1)
  $('timeline').oninput = () => seek(Number($('timeline').value) * route.steps.length / 1000)
  $('camera').checked = !reduced.matches
  $('camera').onchange = translate
  reduced.onchange = () => {
    $('camera').checked = !reduced.matches
    seek(position)
  }
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) toggle(false)
  })
  translate()
  if (!reduced.matches && !document.hidden) toggle(true)
})()
