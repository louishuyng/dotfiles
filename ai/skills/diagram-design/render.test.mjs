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

const [route] = diagram.routes
for (const [name, changes] of [
  ['missing directed edge', { routes: [{ ...route, steps: ['B', 'A'] }] }],
  ['unknown ID', { routes: [{ ...route, steps: ['A', 'Z'] }] }],
  ['missing node metadata', { nodes: { A: diagram.nodes.A } }],
  ['duplicate route labels', { routes: [route, route] }],
  ['empty routes', { routes: [] }],
]) {
  test('rejects ' + name, t => {
    const { status, output } = render(t, { ...diagram, ...changes })
    assert.notEqual(status, 0)
    assert.equal(existsSync(output), false)
  })
}
