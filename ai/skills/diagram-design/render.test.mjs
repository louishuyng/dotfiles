import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import test from 'node:test'

const diagram = {
  title: { en: 'Checkout', vi: 'Thanh toán' },
  mermaid: 'flowchart TD\n  A[Cart] --> B[Pay]',
  nodes: {
    A: { en: 'Review items', vi: 'Kiểm tra giỏ hàng', icon: 'cart' },
    B: { en: 'Send payment', vi: 'Gửi tiền', icon: 'pay' },
  },
  routes: [{ en: 'Purchase', vi: 'Mua hàng', steps: ['A', 'B'] }],
}

function render(t, input, existing) {
  const dir = mkdtempSync(join(tmpdir(), 'diagram-design-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const source = join(dir, 'input.json')
  const output = join(dir, 'output.html')
  writeFileSync(source, JSON.stringify(input))
  if (existing !== undefined) writeFileSync(output, existing)
  const result = spawnSync(process.execPath, ['render.mjs', source, output], {
    cwd: import.meta.dirname,
    encoding: 'utf8',
  })
  if (result.error) throw result.error
  assert.equal(result.signal, null, result.stderr)
  return { status: result.status, stderr: result.stderr, output }
}

test('renders a self-contained bilingual SVG diagram', t => {
  const { status, stderr, output } = render(t, diagram)
  assert.equal(status, 0, stderr)
  const html = readFileSync(output, 'utf8')
  assert.match(html, /<svg\b/)
  assert.doesNotMatch(html, /<(?:script|img|link|image)\b[^>]*\b(?:src|href)=["'](?!data:|#)/i)
  for (const id of Object.keys(diagram.nodes)) assert.ok(html.includes('data-n="' + id + '"'))
  for (const label of ['Cart', 'Pay']) assert.ok(html.includes(label), label)
  for (const item of [diagram.title, ...diagram.routes, ...Object.values(diagram.nodes)]) {
    for (const label of [item.en, item.vi]) assert.ok(html.includes(label), label)
  }
})

test('refuses to overwrite existing output', t => {
  const { status, output } = render(t, diagram, 'keep me')
  assert.notEqual(status, 0)
  assert.equal(readFileSync(output, 'utf8'), 'keep me')
})

const watch = [{ en: 'Registers', vi: 'Thanh ghi', cells: [{ id: 'ra', label: 'ra' }, { id: 'sp', label: 'sp' }] }]
const writing = set => ({ watch, nodes: { ...diagram.nodes, B: { ...diagram.nodes.B, set } } })

test('keeps the watched values in the page', t => {
  const { status, stderr, output } = render(t, { ...diagram, ...writing({ ra: { value: '0x58', from: 'sp' } }) })
  assert.equal(status, 0, stderr)
  assert.match(readFileSync(output, 'utf8'), /0x58/)
})

test('gives an edge that passes a row its own place there', t => {
  const { status, stderr, output } = render(t, {
    ...diagram,
    mermaid: 'flowchart TD\n  A[Cart] --> B[Pay]\n  B --> C[Done]\n  A --> C',
    nodes: { ...diagram.nodes, C: { en: 'Finish', vi: 'Xong', icon: 'confirm' } },
    routes: [{ en: 'Purchase', vi: 'Mua hàng', steps: ['A', 'B', 'C'] }],
  })
  assert.equal(status, 0, stderr)
  const { graph } = JSON.parse(readFileSync(output, 'utf8').match(/id="data">(.*?)<\/script>/s)[1])
  assert.deepEqual(graph.rows.map(row => row.length), [1, 2, 1])
})

const text = { en: 'Text', vi: 'Chữ' }
const option = id => ({ id, name: id, fit: text, price: { en: 'More RAM ' + id, vi: 'Tốn RAM ' + id }, why: text, points: [{ ...text, level: 'ok' }] })
const comparison = {
  title: { en: 'Pick one', vi: 'Chọn một' },
  options: [option('left'), option('right')],
  criteria: [{ en: 'Speed', vi: 'Tốc độ', cells: { left: { ...text, level: 'ok' }, right: { ...text, level: 'bad' } } }],
}
const walking = steps => ({
  nodes: { app: { label: 'App', x: 0, y: 0 }, db: { label: 'DB', x: 1, y: 0 } },
  options: comparison.options.map(item => ({ ...item, steps })),
})

test('renders options as a self-contained comparison', t => {
  const { status, stderr, output } = render(t, { ...comparison, ...walking([{ ...text, from: 'app', to: 'db' }]) })
  assert.equal(status, 0, stderr)
  const html = readFileSync(output, 'utf8')
  assert.doesNotMatch(html, /<!-- \w+ -->/)
  assert.doesNotMatch(html, /<(?:script|img|link|image)\b[^>]*\b(?:src|href)=["'](?!data:|#)/i)
  for (const label of ['Pick one', 'Chọn một', 'More RAM left', 'Tốn RAM right', 'Tốc độ']) assert.ok(html.includes(label), label)
})

test('renders a comparison without paths', t => {
  const { status, stderr } = render(t, comparison)
  assert.equal(status, 0, stderr)
})

for (const [name, changes] of [
  ['one option', { options: [option('left')] }],
  ['four options', { options: ['a', 'b', 'c', 'd'].map(option) }],
  ['two options with one id', { options: [option('left'), option('left')] }],
  ['two recommended options', { options: comparison.options.map(item => ({ ...item, first: true })) }],
  ['an option without a price', { options: [option('left'), { ...option('right'), price: undefined }] }],
  ['an unknown level', { options: [option('left'), { ...option('right'), points: [{ ...text, level: 'great' }] }] }],
  ['a criterion with an empty cell', { criteria: [{ ...text, cells: { left: { ...text, level: 'ok' } } }] }],
  ['a step to an unknown box', walking([{ ...text, from: 'app', to: 'cache' }])],
  ['boxes without steps', walking([])],
]) {
  test('rejects a comparison with ' + name, t => {
    const { status, output } = render(t, { ...comparison, ...changes })
    assert.notEqual(status, 0)
    assert.equal(existsSync(output), false)
  })
}

const [route] = diagram.routes
for (const [name, changes] of [
  ['missing directed edge', { routes: [{ ...route, steps: ['B', 'A'] }] }],
  ['unknown ID', { routes: [{ ...route, steps: ['A', 'Z'] }] }],
  ['missing node metadata', { nodes: { A: diagram.nodes.A } }],
  ['duplicate route labels', { routes: [route, route] }],
  ['empty routes', { routes: [] }],
  ['a write to an unknown cell', writing({ pc: '0' })],
  ['a read from an unknown cell', writing({ ra: { value: '0', from: 'pc' } })],
  ['a value that is not text', writing({ ra: 0 })],
  ['two cells with one id', { watch: [{ ...watch[0], cells: [watch[0].cells[0], watch[0].cells[0]] }] }],
]) {
  test('rejects ' + name, t => {
    const { status, output } = render(t, { ...diagram, ...changes })
    assert.notEqual(status, 0)
    assert.equal(existsSync(output), false)
  })
}
