import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'

const upstream = resolve(import.meta.dirname, '../../vendor/repo-walkthrough')
const builder = join(upstream, 'scripts/build_walkthrough.mjs')

function checkData(data) {
  for (const lang of Object.keys(data.translations || {})) Intl.getCanonicalLocales(lang)
  // The upstream inspector interpolates these fields directly into HTML.
  const fields = [data.branch, data.subpath]
  for (const node of data.nodes) {
    fields.push(node.path, node.label, node.diff?.status, node.diff?.added, node.diff?.deleted, node.url)
    if (node.url && !/^https:\/\/github\.com\//.test(node.url)) throw Error('Expected a GitHub file URL')
  }
  if (fields.some(value => value != null && /[<>"\x00-\x1f]/.test(String(value)))) {
    throw Error('Unsafe inspector metadata')
  }
  if (data.walkthrough.some(step => step.audio)) throw Error('Omit audio paths for standalone HTML')
}

function build(data, dir) {
  checkData(data)
  const script = 'window.WALKTHROUGH_DATA = ' + JSON.stringify(data).replaceAll('<', '\\u003c') + ';'
  const source = join(dir, 'data.js')
  writeFileSync(source, script)
  execFileSync(process.execPath, [builder, '--data', source, '--out-dir', dir, '--mode', 'website', '--no-tts'], {
    cwd: dir,
    stdio: ['ignore', 'ignore', 'inherit'],
  })

  const html = readFileSync(join(dir, 'index.html'), 'utf8')
  const tag = '<script src="data.js"></script>'
  if (!html.includes(tag)) throw Error('Unexpected upstream template')
  const license = readFileSync(join(upstream, 'LICENSE'), 'utf8')
  const languages = readFileSync(join(import.meta.dirname, 'language.js'), 'utf8')
  const init = 'buildGraph();\n  buildTimelineMarks();\n  applyStep(0, { animate: false });'
  if (!html.includes(init)) throw Error('Unexpected graph initialization')
  return html
    .replace(init, () => languages)
    .replace('utter.rate = playbackSpeed;', 'utter.lang = document.documentElement.lang;\n    utter.rate = playbackSpeed;')
    .replaceAll('`STEP ${stepIdx', '`${ui.step || "STEP"} ${stepIdx')
    .replace('  }\n\n  function renderEdgeInspector', '    localizeStatus()\n  }\n\n  function renderEdgeInspector')
    .replace('</header>', '<div id="languages" role="group" aria-label="Language / Ngôn ngữ"></div></header>')
    .replace('</style>', `
      header h1,header .sub,#header-github-link{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
      #languages:not([hidden]){display:flex;gap:3px;flex:none}
      #languages button{font:600 12px var(--mono);color:var(--ink);background:transparent;border:0;border-radius:5px;min-height:36px;min-width:40px;cursor:pointer}
      #languages button[aria-pressed=true]{background:#244472;color:#e2eeff}
      @media(max-width:800px){header .sub,#header-github-link{display:none!important}#languages button{min-height:44px;min-width:44px}}
    </style>`)
    .replace(/<link [^>]*href="https:\/\/fonts\.[^>]+>/g, '')
    .replace(/<title>.*?<\/title>/, '<title>PR Walkthrough</title>')
    .replace(tag, () => '<script>' + script + '</script>')
    .concat('\n<!-- Modified packaging: inline graph data, language controls and offline styles.\n', license, '\n-->\n')
}

const [, , input, output] = process.argv
const data = JSON.parse(readFileSync(input, 'utf8'))
const dir = mkdtempSync(join(tmpdir(), 'pr-walkthrough-'))
try {
  writeFileSync(output, build(data, dir), { flag: 'wx' })
} finally {
  rmSync(dir, { recursive: true, force: true })
}
