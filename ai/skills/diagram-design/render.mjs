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

function render(data) {
  const source = data.mermaid.trim()
  if (!/^flowchart (TD|TB|LR)\s/.test(source) || /[<>&"`%]/.test(source.replaceAll('-->', ''))) {
    throw Error('Expected a plain Mermaid flowchart with short text labels and --> arrows')
  }
  const svg = renderMermaidSVG(source, {
    transparent: true, padding: 16, nodeSpacing: 32, layerSpacing: 36,
  })
  checkGraph(data, svg)
  return svg
    .replace(/<svg [^>]*viewBox="([^"]+)"[^>]*>/, '<svg viewBox="$1" role="group" id="graph">')
    .replace(/<style>[\s\S]*?<\/style>/g, '')
    .replace(/class="node" data-id="([^"]+)"/g, 'class="node" data-n="$1"')
    .replace(/rx="0" ry="0"/g, 'rx="6" ry="6"')
}

const [, , input, output] = process.argv
if (!input || !output) throw Error('Usage: node render.mjs input.json output.html')
const data = JSON.parse(readFileSync(input, 'utf8'))
const graph = render(data)
const payload = JSON.stringify({ ...data, icons }).replaceAll('<', '\\u003c')
const parts = { graph, payload, player: read('./player.js'), fonts }
const html = read('./viewer.html').replace(/<!-- (graph|payload|player|fonts) -->/g, (_, key) => parts[key])
writeFileSync(output, html, { flag: 'wx' })
