import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'

const [, , input, output] = process.argv
const review = JSON.parse(readFileSync(input, 'utf8'))
const esc = text => String(text).replaceAll('&', '&amp;').replaceAll('<', '&lt;')
  .replaceAll('>', '&gt;').replaceAll('"', '&quot;')

function link(url, title) {
  if (!url) return esc(title)
  if (!/^https:\/\/github\.com\//.test(url)) throw Error('Expected a GitHub permalink')
  return '<a target="_blank" rel="noopener noreferrer" href="' + esc(url) + '">' + esc(title) + ' ↗</a>'
}

function embed(dir, name, renderer, data) {
  const json = join(dir, name + '.json')
  const html = join(dir, name + '.html')
  writeFileSync(json, JSON.stringify(data))
  execFileSync(process.execPath, [resolve(import.meta.dirname, renderer), json, html], { stdio: 'inherit' })
  return '<iframe title="' + name + '" sandbox="allow-scripts allow-popups allow-popups-to-escape-sandbox" srcdoc="' +
    esc(readFileSync(html, 'utf8')) + '"></iframe>'
}

function report(dir) {
  const { title, url, summary, standards, spec, tests, files, flow, map } = review
  if (!files.length || new Set(files.map(f => f.path)).size !== files.length) throw Error('Expected distinct files')
  const vi = flow.defaultLanguage !== 'en'
  const tabs = vi ? ['Luồng xử lý', 'Sơ đồ tệp', 'Từng tệp'] : ['Flow', 'File map', 'Files']
  const rows = files.map(f => `<details><summary>${esc(f.path)}</summary><p>${esc(f.role)}</p>
    ${link(f.url, vi ? 'Mã nguồn' : 'Source')}${f.diff ? '<pre>' + esc(f.diff) + '</pre>' : ''}</details>`).join('')
  const buttons = tabs.map((label, i) => `<button aria-pressed="${i === 0}">${label}${i === 2 ? ' (' + files.length + ')' : ''}</button>`)
  return `<!doctype html><html lang="${vi ? 'vi' : 'en'}">
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>${esc(title)}</title>
<style>
main{max-width:1200px;margin:auto;line-height:1.5;overflow-wrap:anywhere}
h1{font-size:22px;margin:6px 0}
nav{display:flex;gap:5px;flex-wrap:wrap;margin:12px 0}
button{min-height:44px;white-space:normal;cursor:pointer}
button[aria-pressed=true]{background:var(--rc-accent,Highlight);color:var(--rc-on-accent,HighlightText)}
iframe{display:block;width:100%;height:clamp(700px,95dvh,900px);border:0}
section:nth-of-type(2){overflow:auto}
section:nth-of-type(2) iframe{min-width:960px;height:740px}
details{border-top:1px solid var(--rc-separator,GrayText);padding:9px 0}
summary{cursor:pointer;font-family:ui-monospace,monospace}
pre{white-space:pre-wrap;overflow-wrap:anywhere}
</style>
<main><h1>${link(url,title)}</h1><p>${esc(summary)}</p>
<details open><summary>Review</summary>
<p><b>Spec:</b> ${esc(spec)} ${link(review.evidence, vi ? 'Đối chiếu' : 'Evidence')}</p>
<p><b>Standards:</b> ${esc(standards)}</p><p><b>Tests:</b> ${esc(tests)}</p></details>
<nav>${buttons.join('')}</nav>
<section>${embed(dir,'Mermaid','../diagram-design/render.mjs',flow)}</section>
<section hidden>${embed(dir,'Google','render.mjs',map)}</section>
<section hidden>${rows}</section></main>
<script>
const tabs = [...document.querySelectorAll('nav button')]
const panels = [...document.querySelectorAll('section')]
for (const [i, button] of tabs.entries()) {
  button.onclick = () => {
    tabs.forEach((tab,j) => tab.setAttribute('aria-pressed', String(i === j)))
    panels.forEach((panel,j) => panel.hidden = i !== j)
    window.dispatchEvent(new Event('resize'))
  }
}
</script></html>`
}

const dir = mkdtempSync(join(tmpdir(), 'pr-review-'))
try {
  writeFileSync(output, report(dir), { flag: 'wx' })
} finally {
  rmSync(dir, { recursive: true, force: true })
}
