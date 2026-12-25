import { readFileSync, writeFileSync } from 'node:fs'
import { renderMermaidSVG } from '../../vendor/pretty-mermaid/node_modules/beautiful-mermaid/dist/index.js'

const read = file => readFileSync(new URL(file, import.meta.url), 'utf8')
const icons = JSON.parse(read('./icons.json'))
const fontData = file => readFileSync(new URL('./fonts/' + file, import.meta.url)).toString('base64')
const fonts = read('./fonts/fonts.css')
  .replace(/url\(([\w-]+\.woff2)\)/g, (_, file) => 'url(data:font/woff2;base64,' + fontData(file) + ')')

function localized(value, name) {
  for (const lang of ['en', 'vi']) {
    if (typeof value?.[lang] !== 'string' || !value[lang].trim()) throw Error('Missing ' + name + '.' + lang)
  }
}

function checkGraph(data, svg) {
  localized(data.title, 'title')
  const ids = new Set([...svg.matchAll(/class="node" data-id="([^"]+)"/g)].map(m => m[1]))
  const links = new Set([...svg.matchAll(/class="edge" data-from="([^"]+)" data-to="([^"]+)"/g)]
    .map(m => m[1] + ':' + m[2]))
  if (!ids.size || ids.size > 9 || links.size > 12) throw Error('Use 1–9 nodes and up to 12 edges')
  for (const id of ids) {
    const node = data.nodes?.[id]
    localized(node, 'node ' + id)
    if (!Object.hasOwn(icons, node.icon)) throw Error('Unknown icon at ' + id)
  }
  if (!Array.isArray(data.routes) || !data.routes.length) throw Error('Expected routes')
  const seen = new Set()
  for (const route of data.routes) {
    localized(route, 'route')
    for (const lang of ['en', 'vi']) {
      const key = lang + ':' + route[lang].trim().toLowerCase()
      if (seen.has(key)) throw Error('Duplicate route: ' + key)
      seen.add(key)
    }
    if (!Array.isArray(route.steps) || !route.steps.length) throw Error('Expected steps')
    if (new Set(route.steps).size !== route.steps.length) throw Error('Split loops into separate routes')
    for (const [i, id] of route.steps.entries()) {
      if (!ids.has(id)) throw Error('Unknown node: ' + id)
      const edge = route.steps[i - 1] + ':' + id
      if (i && !links.has(edge)) throw Error('Missing edge: ' + edge)
    }
  }
  for (const id of ids) {
    if (!data.routes.some(route => route.steps.includes(id))) throw Error('Unreachable node: ' + id)
  }
}

function attributes(tag) {
  return Object.fromEntries([...tag.matchAll(/([\w-]+)="([^"]*)"/g)].map(([, name, value]) => [name, value]))
}

function readNodes(svg) {
  return [...svg.matchAll(/(<g class="node"[^>]*>)([\s\S]*?)<\/g>/g)].map(([, tag, body]) => {
    const node = attributes(tag)
    const text = attributes(body.match(/<text[^>]*>/)[0])
    return { id: node['data-id'], label: node['data-label'], x: Number(text.x), y: Number(text.y) }
  })
}

function readEdges(svg) {
  return [...svg.matchAll(/<polyline class="edge"[^>]*>/g)].map(([tag]) => {
    const edge = attributes(tag)
    const points = edge.points.split(' ').map(point => point.split(',').map(Number))
    return { from: edge['data-from'], to: edge['data-to'], label: edge['data-label'] ?? '', points }
  })
}

// The longest way from a start gives the row. An edge that closes a loop does not count.
function rankNodes(nodes, edges) {
  const ranks = new Map()
  const open = new Set()
  function rank(id) {
    if (ranks.has(id)) return ranks.get(id)
    open.add(id)
    const before = edges.filter(edge => edge.to === id && !open.has(edge.from)).map(edge => rank(edge.from) + 1)
    open.delete(id)
    ranks.set(id, Math.max(0, ...before))
    return ranks.get(id)
  }
  nodes.forEach(node => rank(node.id))
  return ranks
}

function crossAt(points, main, along, cross) {
  const i = points.findIndex((point, n) => n && (points[n - 1][along] - main) * (point[along] - main) <= 0)
  if (i < 1) return points[0][cross]
  const [from, to] = [points[i - 1], points[i]]
  const share = to[along] === from[along] ? 0 : (main - from[along]) / (to[along] - from[along])
  return from[cross] + (to[cross] - from[cross]) * share
}

// Rows of nodes in Mermaid's order. An edge that passes a row gets a place of its own there.
function layout(svg, direction) {
  const nodes = readNodes(svg)
  const edges = readEdges(svg)
  const [along, cross] = direction === 'LR' ? [0, 1] : [1, 0]
  const ranks = rankNodes(nodes, edges)
  const rows = Array.from({ length: Math.max(...ranks.values()) + 1 }, () => [])
  for (const { id, x, y } of nodes) rows[ranks.get(id)].push({ id, main: [x, y][along], at: [x, y][cross] })
  const middles = rows.map(row => row.reduce((sum, node) => sum + node.main, 0) / row.length)
  edges.forEach((edge, index) => {
    const [first, last] = [ranks.get(edge.from), ranks.get(edge.to)].sort((a, b) => a - b)
    for (let row = first + 1; row < last; row++) rows[row].push({ edge: index, at: crossAt(edge.points, middles[row], along, cross) })
  })
  return {
    direction,
    nodes: nodes.map(({ id, label }) => ({ id, label })),
    edges: edges.map(({ from, to, label }) => ({ from, to, label })),
    rows: rows.map(row => row.sort((a, b) => a.at - b.at).map(({ id, edge }) => id === undefined ? { edge } : { id })),
  }
}

function checkWatch(data) {
  const groups = data.watch ?? []
  const ids = new Set()
  if (groups.length > 2) throw Error('Use up to 2 watch groups')
  for (const group of groups) {
    localized(group, 'watch group')
    if (!group.cells?.length || group.cells.length > 5) throw Error('Use 1–5 cells in a watch group')
    for (const cell of group.cells) {
      if (!cell.id || !cell.label || ids.has(cell.id)) throw Error('Each watch cell needs its own id and a label')
      if (cell.note) localized(cell.note, 'note of ' + cell.id)
      ids.add(cell.id)
    }
  }
  for (const [id, node] of Object.entries(data.nodes)) {
    for (const [cell, change] of Object.entries(node.set ?? {})) {
      if (!ids.has(cell)) throw Error('Node ' + id + ' sets an unknown cell: ' + cell)
      if (change?.from !== undefined && !ids.has(change.from)) throw Error('Node ' + id + ' reads an unknown cell: ' + change.from)
      if (typeof (change?.value ?? change) !== 'string') throw Error('Write the value of ' + cell + ' at ' + id + ' as text')
    }
  }
}

function render(data) {
  const source = data.mermaid.trim()
  const direction = source.match(/^flowchart (TD|TB|LR)\s/)?.[1]
  if (!direction || /[<>&"`%]/.test(source.replaceAll('-->', ''))) {
    throw Error('Expected a plain Mermaid flowchart with short text labels and --> arrows')
  }
  const svg = renderMermaidSVG(source, { transparent: true })
  checkGraph(data, svg)
  checkWatch(data)
  const graph = layout(svg, direction)
  const boxes = graph.nodes.map(({ id, label }) => `<button class="node" data-n="${id}"><span class="name">`
    + `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${icons[data.nodes[id].icon]}"/></svg>${label}</span></button>`)
  return { graph, boxes: boxes.join('\n') }
}

function checkSteps(option, nodes) {
  if (!Array.isArray(option.steps) || !option.steps.length || option.steps.length > 4) throw Error('Use 1–4 steps in ' + option.id)
  for (const step of option.steps) {
    localized(step, 'step of ' + option.id)
    if (!Object.hasOwn(nodes, step.from) || !Object.hasOwn(nodes, step.to)) throw Error('Unknown node in a step of ' + option.id)
    if (step.from === step.to) throw Error('A step of ' + option.id + ' goes nowhere')
  }
}

function checkCompare({ title, options, criteria, nodes }) {
  localized(title, 'title')
  if (!Array.isArray(options) || options.length < 2 || options.length > 3) throw Error('Compare 2 or 3 options')
  const ids = options.map(option => option.id)
  if (ids.some(id => !/^[\w-]+$/.test(id ?? '')) || new Set(ids).size !== ids.length) throw Error('Each option needs its own id')
  if (options.filter(option => option.first).length > 1) throw Error('Mark at most one option as first')
  const checkLevel = (item, name) => {
    localized(item, name)
    if (!['ok', 'mid', 'bad'].includes(item.level)) throw Error('Use ok, mid or bad at ' + name)
  }
  for (const [id, node] of Object.entries(nodes ?? {})) {
    if (typeof node.label !== 'string' || !node.label || node.label.length > 9) throw Error('Use a label of 1–9 characters at ' + id)
    if (![node.x, node.y].every(at => at >= 0 && at <= 1)) throw Error('Place ' + id + ' with x and y from 0 to 1')
  }
  for (const option of options) {
    if (typeof option.name !== 'string' || !option.name.trim()) throw Error('Missing name of ' + option.id)
    for (const key of ['fit', 'price', 'why']) localized(option[key], option.id + '.' + key)
    if (!Array.isArray(option.points) || !option.points.length || option.points.length > 6) throw Error('Use 1–6 points in ' + option.id)
    for (const point of option.points) checkLevel(point, 'a point of ' + option.id)
    if (nodes) checkSteps(option, nodes)
  }
  if (!Array.isArray(criteria) || !criteria.length) throw Error('Expected criteria')
  for (const row of criteria) {
    localized(row, 'criterion')
    for (const id of ids) checkLevel(row.cells?.[id], row.en + ' of ' + id)
  }
}

function flowPage(data) {
  const { graph, boxes } = render(data)
  return ['./viewer.html', { boxes, payload: { ...data, graph }, player: read('./player.js') }]
}

function comparePage(data) {
  checkCompare(data)
  return ['./compare.html', { payload: data, compare: read('./compare.js') }]
}

const [, , input, output] = process.argv
if (!input || !output) throw Error('Usage: node render.mjs input.json output.html')
const data = JSON.parse(readFileSync(input, 'utf8'))
const [page, own] = data.options ? comparePage(data) : flowPage(data)
const parts = { ...own, payload: JSON.stringify(own.payload).replaceAll('<', '\\u003c'), veins: read('./veins.js'), fonts }
const html = read(page).replace(/<!-- (boxes|payload|veins|player|compare|fonts) -->/g, (_, key) => parts[key])
writeFileSync(output, html, { flag: 'wx' })
