import assert from 'node:assert/strict';
import { mkdtemp, mkdir, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { resolve, shelf } from './library.mjs';

test('resolve keeps requests inside the root', () => {
  assert.equal(resolve('/books', '/react/index.html'), '/books/react/index.html');
  assert.equal(resolve('/books', '/../etc/passwd'), null);
  assert.equal(resolve('/books', '/%2e%2e/%2e%2e/etc/passwd'), null);
  assert.equal(resolve('/books', '/../books-private/x'), null);
});

test('shelf lists only folders with a cover, with title, thesis and chapters', async () => {
  const root = await mkdtemp(path.join(tmpdir(), 'shelf-'));
  await mkdir(path.join(root, 'git-commit'));
  await mkdir(path.join(root, 'draft'));
  await writeFile(path.join(root, 'git-commit/index.html'), '<html data-book="git-commit"><main><p class="meta">Git 2 · 1 chapter</p><h1>Git <b>commit</b></h1><p class="lede" data-part="thesis">A folder of files.</p><li><a href="01-add.html">Where does it go?<span class="meta">x</span></a></li></main>');
  assert.deepEqual(await shelf(root), [{ folder: 'git-commit', vi: false, slug: 'git-commit', title: 'Git commit', meta: 'Git 2 · 1 chapter', thesis: 'A folder of files.', chapters: [{ href: '01-add.html', question: 'Where does it go?' }] }]);
});
