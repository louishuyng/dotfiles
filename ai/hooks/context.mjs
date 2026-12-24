import { execFile } from 'node:child_process';
import { homedir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { promisify } from 'node:util';

const run = promisify(execFile);
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');

// Agent Hub decides which shared texts an agent gets; extensions only pass them on.
export async function hookContexts(agent) {
  const program = path.join(homedir(), '.local/bin/agent-hub');
  const { stdout } = await run(program, ['-root', root, 'context', agent], { maxBuffer: 16 * 1024 * 1024 });
  return JSON.parse(stdout);
}
