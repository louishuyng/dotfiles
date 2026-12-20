import { expect, test } from 'bun:test'
import { createTestRenderer } from '@opentui/core/testing'
import { runApp, type Engine } from './index.ts'

function fakeEngine(preview: string[]) {
  const calls: string[][] = []
  const engine: Engine = {
    list: async () => [
      { id: 'core', label: 'Essential CLI' },
      { id: 'fish', label: 'Fish shell' },
    ],
    run(args, onLine) {
      calls.push(args)
      const lines = args.includes('--dry-run') ? preview : ['  [1/2] core', '  [OK] core complete', '  [2/2] fish', '  [FAIL] fish failed (exit 3).']
      lines.forEach(onLine)
      return { done: Promise.resolve(args.includes('--dry-run') ? 0 : 3), stop() {} }
    },
  }
  return { engine, calls }
}

test('select, review, then apply drives the engine and reports the failed task', async () => {
  const { renderer, mockInput, waitForFrame } = await createTestRenderer({ width: 100, height: 20 })
  const { engine, calls } = fakeEngine(['  + core', '  [INFO] Preview complete. Conflicts: 0. No changes made.'])
  const exit = runApp(renderer, engine, { platform: 'mac' })

  await waitForFrame((frame) => frame.includes('[x] core') && frame.includes('Tasks 2/2'))
  mockInput.pressKey('l')
  mockInput.pressEnter()
  await waitForFrame((frame) => frame.includes('Conflicts: 0') && frame.includes('enter apply (links only)'))
  expect(calls[0]).toEqual(['--tasks', 'core,fish', '--dry-run', '--links-only'])

  mockInput.pressEnter()
  await waitForFrame((frame) => frame.includes('✔ core') && frame.includes('✖ fish') && frame.includes('Failed (exit 3)'))
  expect(calls[1]).toEqual(['--tasks', 'core,fish', '--yes', '--links-only'])

  mockInput.pressKey('q')
  expect(await exit).toBe(3)
  renderer.destroy()
})

test('conflicts block apply until backup is on, and package installs need authorization', async () => {
  const { renderer, mockInput, waitForFrame } = await createTestRenderer({ width: 100, height: 20 })
  const { engine, calls } = fakeEngine(['  [INFO] Preview complete. Conflicts: 2. No changes made.'])
  let asked = 0
  const exit = runApp(renderer, engine, { platform: 'mac', authorize: async () => (asked++, false) })

  await waitForFrame((frame) => frame.includes('[x] core'))
  mockInput.pressEnter()
  await waitForFrame((frame) => frame.includes('2 existing config(s) in the way'))
  mockInput.pressEnter()
  await waitForFrame((frame) => frame.includes('2 existing config(s) in the way'))
  expect(calls).toHaveLength(1)

  mockInput.pressKey('b')
  await waitForFrame((frame) => frame.includes('backup on'))
  expect(calls[1]).toEqual(['--tasks', 'core,fish', '--dry-run', '--backup'])

  mockInput.pressEnter()
  await waitForFrame((frame) => frame.includes('Administrator access was not granted'))
  expect(asked).toBe(1)
  expect(calls).toHaveLength(2)

  mockInput.pressKey('q')
  expect(await exit).toBe(0)
  renderer.destroy()
})
