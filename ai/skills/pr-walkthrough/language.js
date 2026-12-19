const vietnamese = {
  step: 'BƯỚC', fit: 'Vừa khung', graph: 'Sơ đồ kiến trúc',
  added: 'Thêm mới', modified: 'Đã sửa', removed: 'Đã xóa', renamed: 'Đổi tên',
  zoomOutBtn: 'Thu nhỏ', zoomResetBtn: 'Xem toàn bộ sơ đồ', zoomInBtn: 'Phóng to',
  prevBtn: 'Về đầu hoặc bước trước', back5Btn: 'Lùi 5 giây', playBtn: 'Phát hoặc tạm dừng',
  fwd5Btn: 'Tiến 5 giây', nextBtn: 'Bước tiếp theo',
  timeline: 'Chọn hoặc kéo để chuyển bước', camera: 'Kéo để di chuyển, cuộn để thu phóng',
  speed: 'Tốc độ phát',
}

const buttons = $('#languages')
const records = [
  ...DATA.layers.map(item => [item, 'layers', item.id, ['name']]),
  ...DATA.nodes.map(item => [item, 'nodes', item.id, ['sub', 'role']]),
  ...DATA.edges.map(item => [item, 'edges', item.id, ['detail']]),
  ...DATA.walkthrough.map(item => [item, 'steps', item.step, ['title', 'summary', 'narration']]),
]
const originals = records.map(([item]) => ({ ...item }))
const tools = [...document.querySelectorAll('[title]')].map(el => ({
  el, title: el.title, key: el.id || (el.matches('.cam-controls') ? 'camera' : 'speed'),
}))
let ui = {}

function localizeStatus() {
  const badge = $('.diff-status-pill')
  if (badge && Object.hasOwn(ui, badge.textContent)) badge.textContent = ui[badge.textContent]
}

function changeLanguage(lang) {
  const text = DATA.translations?.[lang] || {}
  ui = { ...(lang === 'vi' ? vietnamese : {}), ...text.ui }
  document.documentElement.lang = lang
  $('header h1').textContent = text.title || repoTitle
  $('header .sub').textContent = text.subtitle || repoSub
  document.title = text.title || repoTitle
  $('#zoomResetBtn').textContent = ui.fit || 'Fit'
  svg.setAttribute('aria-label', ui.graph || 'Architecture graph')
  for (const {el, key, title} of tools) {
    el.title = ui[key] || title
    if (el.tagName === 'BUTTON') el.setAttribute('aria-label', el.title)
  }
  for (const button of buttons.children) {
    button.setAttribute('aria-pressed', String(button.lang === lang))
  }
  records.forEach(([item, group, key, fields], index) => {
    for (const field of fields) {
      item[field] = text[group]?.[key]?.[field] || originals[index][field]
    }
  })

  const node = selectedNodeId
  const edge = selectedEdgeId
  const viewport = { ...curVB }
  pausePlayback()
  currentInspectorNodeId = null
  buildGraph()
  applyStep(stepIdx, { animate: false })
  if (node) selectNode(node)
  if (edge) selectEdge(edge)
  setVB(viewport)
}

buttons.addEventListener('keydown', event => event.stopPropagation())
const languages = new Set(['en', ...Object.keys(DATA.translations || {})])
for (const lang of languages) {
  const button = document.createElement('button')
  button.lang = lang
  button.textContent = lang.toUpperCase()
  button.title = new Intl.DisplayNames([lang], { type: 'language' }).of(lang)
  button.setAttribute('aria-label', button.title)
  button.onclick = () => {
    if (document.documentElement.lang !== lang) changeLanguage(lang)
  }
  buttons.append(button)
}
buttons.hidden = languages.size < 2
buildTimelineMarks()
changeLanguage(languages.has(DATA.defaultLanguage) ? DATA.defaultLanguage : 'en')
