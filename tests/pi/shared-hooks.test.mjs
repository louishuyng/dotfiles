import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { homedir, tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import test, { after, before } from 'node:test';
import { fileURLToPath } from 'node:url';

const repository = fileURLToPath(new URL('../..', import.meta.url));
const home = mkdtempSync(join(tmpdir(), 'shared-hooks-'));
const program = join(home, '.local/bin/agent-hub');
const contexts = agent => JSON.parse(execFileSync(program, ['-root', repository, 'context', agent], { encoding: 'utf8' }));

before(() => {
  const cwd = join(repository, 'ai/agent-hub/server');
  const version = readFileSync(join(cwd, 'package.blood'), 'utf8').match(/toolchain: "([0-9.]+)"/)[1];
  const blood = join(homedir(), `.blood/toolchains/v${version}/blood`);
  mkdirSync(dirname(program), { recursive: true });
  execFileSync(blood, ['pkg', 'fetch'], { cwd });
  execFileSync(blood, ['build', 'hub.main', '-o', program], { cwd });
  process.env.HOME = home;
});
after(() => rmSync(home, { recursive: true, force: true }));

test('the OpenCode plugin adds the shared contexts after existing instructions', async () => {
  const { default: plugin } = await import('../../ai/plugins/opencode/shared-hooks/index.mjs');
  const handlers = new Map();
  await plugin.setup({ session: { hook: async (name, handler) => handlers.set(name, handler) } });
  const existing = { type: 'text', text: 'Keep this instruction' };
  const system = [existing];

  await handlers.get('context')({ system });

  const expected = contexts('opencode');
  assert.ok(expected.length > 0);
  assert.deepEqual(system, [existing, ...expected.map(text => ({ type: 'text', text }))]);
});

test('the Pi extension appends the shared contexts to the system prompt', async () => {
  const { default: extension } = await import('../../ai/hooks/pi-extension.ts');
  const handlers = new Map();
  extension({ on: (name, handler) => handlers.set(name, handler) });

  const result = await handlers.get('before_agent_start')({ systemPrompt: 'Existing system' });

  const expected = contexts('pi');
  assert.equal(result?.systemPrompt, expected.length ? ['Existing system', ...expected].join('\n\n') : undefined);
});
