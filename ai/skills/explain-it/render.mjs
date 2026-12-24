import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'

function escape(value) {
  if (typeof value !== 'string' || !value.trim()) throw Error('Expected non-empty text')
  return value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;')
}

function bilingual({ vi, en }) {
  return `<span lang="vi">${escape(vi)}</span><span lang="en">${escape(en)}</span>`
}

function label(vi, en) {
  return bilingual({ vi, en })
}

function evidence(item) {
  let title = escape(item.label)
  if (item.url) {
    if (new URL(item.url).protocol !== 'https:') throw Error('Expected HTTPS evidence')
    title = `<a href="${escape(item.url)}" target="_blank" rel="noreferrer">${title} ↗</a>`
  }
  const raw = item.raw ? `<pre>${escape(item.raw)}</pre>` : ''
  return `<li>${title}<p>${bilingual(item.result)}</p>${raw}</li>`
}

function render(dir, skill, input) {
  const source = join(dir, skill + '.json')
  const output = join(dir, skill + '.html')
  writeFileSync(source, JSON.stringify(input))
  const renderer = resolve(import.meta.dirname, '..', skill, 'render.mjs')
  execFileSync(process.execPath, [renderer, source, output], { stdio: 'inherit' })
  return readFileSync(output, 'utf8')
}

function report(data, dir) {
  if (!['hold', 'review'].includes(data.status)) throw Error('Expected hold or review')
  if (!data.evidence?.length) throw Error('Expected evidence or a documented gap')
  const viewer = render(dir, 'diagram-design', data.flow)
  if (!viewer.includes('</header>') || !viewer.includes('</main>')) throw Error('Unexpected flow template')
  const verdict = data.status === 'hold'
    ? label('Tạm dừng', 'Hold')
    : label('Sẵn sàng để con người đánh giá', 'Ready for human review')
  const intro = `<section class="brief"><strong>${verdict}</strong>
    <p>${bilingual(data.summary)}</p></section>`
  const scene = data.scene ? `<section class="scene"><iframe sandbox="allow-scripts"
    title="${escape(data.scene.title)}" srcdoc="${escape(readFileSync(data.scene.page, 'utf8'))}"></iframe></section>` : ''
  const map = data.map ? `<details><summary>${label('Sơ đồ tệp', 'File map')}</summary>
    <div class="map"><iframe sandbox="allow-scripts allow-popups allow-popups-to-escape-sandbox"
    title="File map" loading="lazy" srcdoc="${escape(render(dir, 'pr-walkthrough', data.map))}"></iframe></div></details>` : ''
  const body = `<section class="brief">
    <div class="comparison">
      <div><h2>${label('Trước', 'Before')}</h2><p>${bilingual(data.before)}</p></div>
      <div><h2>${label('Sau', 'After')}</h2><p>${bilingual(data.after)}</p></div>
    </div>
    <h2>${label('Lựa chọn và đánh đổi', 'Trade-offs')}</h2><p>${bilingual(data.tradeoff)}</p>
    <h2>${label('Khi có sự cố', 'Failure response')}</h2><p>${bilingual(data.failure)}</p>
    <h2>${label('Điểm chưa xác minh', 'Open gaps')}</h2><p>${bilingual(data.gaps)}</p>
    <h2>${label('Bằng chứng', 'Evidence')}</h2><ol>${data.evidence.map(evidence).join('')}</ol>
    ${map}
    <h2>${label('Quyết định cần người phụ trách', 'Human decision')}</h2>
    <p>${bilingual(data.action)}</p>
  </section>`
  const style = `
  html[lang="vi"] .brief [lang="en"],html[lang="en"] .brief [lang="vi"]{display:none}
  .brief{overflow-wrap:anywhere}
  .brief h2{font-size:16px;margin:20px 0 4px}
  .brief p{margin:4px 0 12px;max-width:72ch}
  .brief ol{padding-left:22px}
  .brief a{color:var(--active)}
  .brief pre{padding:10px;background:var(--paper)}
  .comparison{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(250px,100%),1fr));gap:0 24px}
  .brief strong{color:${data.status === 'hold' ? 'var(--other)' : 'var(--active)'}}
  .map{overflow:auto}
  .scene iframe{display:block;width:100%;max-width:760px;height:calc(min(100vw,760px)*.625 + 300px);border:none}
  .map iframe{width:100%;min-width:960px;height:740px;border:none}
  `
  return viewer.replace('</style>', () => style + '</style>')
    .replace('</header>', () => '</header>' + intro + scene)
    .replace('</main>', () => body + '</main>')
}

const [, , input, output] = process.argv
if (!input || !output) throw Error('Usage: node render.mjs input.json output.html')
const dir = mkdtempSync(join(tmpdir(), 'explain-it-'))
try {
  const data = JSON.parse(readFileSync(input, 'utf8'))
  writeFileSync(output, report(data, dir), { flag: 'wx' })
} finally {
  rmSync(dir, { recursive: true, force: true })
}
