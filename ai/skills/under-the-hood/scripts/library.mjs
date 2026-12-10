#!/usr/bin/env node
// Serve every under-the-hood book from one folder, with a searchable shelf at "/".
//
//   node library.mjs              serve on $PORT (Portless sets it), loopback only
//   node library.mjs install      start at login as http://stacks.localhost
//   node library.mjs uninstall    remove the login service
import { createServer } from 'node:http';
import { execFileSync } from 'node:child_process';
import { readFile, readdir, realpath, mkdir, writeFile, rm, access } from 'node:fs/promises';
import { homedir } from 'node:os';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const home = homedir();
const here = path.dirname(fileURLToPath(import.meta.url));
const books = process.env.UNDER_THE_HOOK_BOOKS || path.join(home, 'LX14/books/under-the-hook');
const name = 'stacks';
const label = 'dev.under-the-hook';
const types = { '.html': 'text/html; charset=utf-8', '.css': 'text/css', '.js': 'text/javascript', '.mjs': 'text/javascript', '.cjs': 'text/plain; charset=utf-8', '.md': 'text/plain; charset=utf-8', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png' };

// Glass books on a shelf, one leaning.
const icon = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#3b9eff"/><stop offset="1" stop-color="#0ac7b4"/></linearGradient><linearGradient id="s" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".5"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></linearGradient></defs><rect width="64" height="64" rx="15" fill="url(#g)"/><rect x="1" y="1" width="62" height="32" rx="14" fill="url(#s)" opacity=".55"/><rect x="13" y="20" width="10" height="28" rx="2.5" fill="#fff" fill-opacity=".95"/><rect x="25" y="13" width="10" height="35" rx="2.5" fill="#fff" fill-opacity=".7"/><rect x="39" y="18" width="10" height="30" rx="2.5" fill="#fff" fill-opacity=".4" stroke="#fff" stroke-opacity=".85" stroke-width="1.2" transform="rotate(-14 49 48)"/><rect x="9" y="48" width="46" height="4.5" rx="2.25" fill="#fff"/><rect x=".75" y=".75" width="62.5" height="62.5" rx="14.25" fill="none" stroke="#fff" stroke-opacity=".35" stroke-width="1.5"/></svg>';
const escape = (text) => text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;').replaceAll('"', '&quot;');
const text = (html) => (html || '').replace(/<[^>]+>/g, '').replace(/\s+/g, ' ').trim();

// The file a request path names, or null when it would leave the root.
export function resolve(root, urlPath) {
  const file = path.join(root, decodeURIComponent(urlPath.split('?')[0]));
  return file === root || file.startsWith(root + path.sep) ? file : null;
}

// One entry per folder that holds a cover. The text is already plain; escape it on output.
export async function shelf(root) {
  const entries = [];
  for (const folder of (await readdir(root, { withFileTypes: true })).filter((e) => e.isDirectory()).map((e) => e.name).sort()) {
    const cover = await readFile(path.join(root, folder, 'index.html'), 'utf8').catch(() => null);
    if (!cover) continue;
    entries.push({
      folder,
      vi: await access(path.join(root, folder, 'vi/index.html')).then(() => true, () => false),
      slug: cover.match(/data-book="([^"]+)"/)?.[1] || folder,
      title: text(cover.match(/<h1[^>]*>([\s\S]*?)<\/h1>/)?.[1]) || folder,
      meta: text(cover.match(/<main[\s\S]*?<p class="meta">([\s\S]*?)<\/p>/)?.[1]),
      thesis: text(cover.match(/data-part="thesis"[^>]*>([\s\S]*?)<\/p>/)?.[1]),
      chapters: [...cover.matchAll(/<li><a href="(\d\d-[^"]+)">([\s\S]*?)<span/g)].map((m) => ({ href: m[1], question: text(m[2]) })),
    });
  }
  return entries;
}

function page(entries) {
  const items = entries.map((b, i) => {
    const at = `/${escape(b.folder)}/`;
    const color = 1 + [...b.folder].reduce((sum, c) => sum + c.charCodeAt(0), 0) % 6;
    const facts = b.meta.split(' · ').filter(Boolean);
    return `
      <li data-book="${escape(b.slug)}"${b.vi ? ' data-vi' : ''} style="--c: var(--color-book-${color})">
        <a class="cover" href="${at}index.html">
          <span class="name">${escape(b.title.split(',')[0])}</span>
          <span class="foot"><span class="version">${escape(facts[0] || '')}</span><span data-progress>${b.chapters.length} chapters</span></span>
        </a>
        <dialog aria-labelledby="book-${i}">
          <form method="dialog"><button class="close" aria-label="Close">×</button></form>
          <div class="spread">
            <div class="page">
              <h2 id="book-${i}">${escape(b.title)}</h2>
              <ul class="facts">${facts.map((fact) => `<li>${escape(fact)}</li>`).join('')}</ul>
              <p class="thesis">${escape(b.thesis)}</p>
              <p><a class="go" autofocus href="${at}index.html">Open the book</a></p>
            </div>
            <div class="page">
              <h3>Contents</h3>
              <ol class="chapters">${b.chapters.map((c) => `<li><a href="${at}${escape(c.href)}"><span class="n">${escape(c.href.slice(0, 2))}</span><span>${escape(c.question)}</span><span class="state"></span></a></li>`).join('')}</ol>
            </div>
          </div>
        </dialog>
      </li>`;
  }).join('');
  return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <meta name="color-scheme" content="light dark">
  <title>The Stacks</title>
  <link rel="icon" type="image/svg+xml" href="/favicon.svg">
  <link href="https://fonts.googleapis.com/css2?family=Geist:wght@400..600&family=Geist+Mono:wght@400..600&display=swap" rel="stylesheet" referrerpolicy="no-referrer">
  <link rel="stylesheet" href="/_shelf/shelf.css">
</head>
<body>
  <header class="bar">
    <h1 class="wordmark"><img src="/favicon.svg" alt="" width="28" height="28">The Stacks</h1>
    <div class="search">
      <label class="visually-hidden" for="q">Search books and chapter questions</label>
      <input id="q" type="search" placeholder="Search books and chapters" autocomplete="off">
    </div>
    <p class="count">${entries.length} ${entries.length === 1 ? 'book' : 'books'}</p>
    <button class="theme" type="button" id="theme" hidden></button>
  </header>
  <main>
    ${entries.length ? '' : '<p class="note">The shelf is empty. Run <code>/under-the-hood &lt;tool&gt;</code> to write the first book.</p>'}
    <div class="note" id="none" role="status" hidden>
      <p>No book or chapter matches.</p>
      <button type="button" id="clear">Clear the search</button>
    </div>
    <ul class="stacks">${items}
    </ul>
    <section class="found" id="found" hidden>
      <h2>Chapters that match</h2>
      <ul class="hits" id="hits"></ul>
    </section>
  </main>
  <script>
    // Same key as book.js: one theme for the shelf and every book.
    const root = document.documentElement;
    const theme = document.getElementById('theme');
    const scheme = () => root.dataset.theme || (matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark');
    try { const saved = localStorage.getItem('under-the-hood:theme'); if (saved === 'light' || saved === 'dark') root.dataset.theme = saved; } catch {}
    const label = () => { theme.textContent = scheme() === 'dark' ? 'Light' : 'Dark'; };
    label();
    theme.hidden = false;
    theme.addEventListener('click', () => {
      root.dataset.theme = scheme() === 'dark' ? 'light' : 'dark';
      try { localStorage.setItem('under-the-hood:theme', root.dataset.theme); } catch {}
      label();
    });
    const books = [...document.querySelectorAll('[data-book]')];
    for (const book of books) {
      const dialog = book.querySelector('dialog');
      const cover = book.querySelector('.cover');
      // The language picked inside a book (book.js keeps it) opens every book that has that edition.
      let lang = null;
      try { lang = localStorage.getItem('under-the-hood:lang'); } catch {}
      if (lang === 'vi' && 'vi' in book.dataset) {
        for (const link of book.querySelectorAll('a[href]')) link.setAttribute('href', link.getAttribute('href').replace(/[^/]+$/, 'vi/$&'));
      }
      const links = [...dialog.querySelectorAll('.chapters a')];
      // The place book.js keeps for each book: the last page read.
      let at = null;
      try { at = JSON.parse(localStorage.getItem('under-the-hood:' + book.dataset.book + ':at')); } catch {}
      const here = at && links.findIndex((link) => link.getAttribute('href').split('/').pop() === at.page);
      const go = dialog.querySelector('.go');
      if (at && here >= 0) {
        links[here].classList.add('read');
        links[here].querySelector('.state').textContent = 'you are here';
        book.querySelector('[data-progress]').textContent = 'Chapter ' + (here + 1) + ' of ' + links.length;
        cover.style.setProperty('--read', (here + 1) / links.length);
        go.href = links[here].href;
        go.textContent = 'Continue with chapter ' + (here + 1);
      } else if (at && typeof at.page === 'string' && /^[\\w.-]+\\.html$/.test(at.page)) {
        go.href = go.getAttribute('href').replace(/[^/]+$/, at.page);
        go.textContent = 'Continue reading';
      }
      cover.setAttribute('aria-haspopup', 'dialog');
      cover.addEventListener('click', (event) => {
        if (event.metaKey || event.ctrlKey || event.shiftKey || event.button) return;
        event.preventDefault();
        dialog.showModal();
      });
      dialog.addEventListener('click', (event) => { if (event.target === dialog) dialog.close(); });
    }
    const q = document.getElementById('q');
    const hits = document.getElementById('hits');
    const cell = (className, text) => Object.assign(document.createElement('span'), { className, textContent: text });
    function search() {
      const words = q.value.toLowerCase().split(/\\s+/).filter(Boolean);
      const has = (text) => words.every((word) => text.toLowerCase().includes(word));
      let shown = 0;
      hits.replaceChildren();
      for (const book of books) {
        const title = book.querySelector('h2').textContent;
        const matches = [...book.querySelectorAll('.chapters a')].filter((link) => has(link.children[1].textContent));
        const whole = has(title + ' ' + book.querySelector('.thesis').textContent + ' ' + book.querySelector('.facts').textContent);
        book.hidden = !(whole || matches.length);
        if (!book.hidden) shown++;
        if (!words.length) continue;
        for (const link of matches) {
          const hit = hits.appendChild(document.createElement('li')).appendChild(document.createElement('a'));
          hit.href = link.href;
          hit.append(cell('n', link.children[0].textContent), cell('', link.children[1].textContent), cell('from', title));
        }
      }
      document.getElementById('none').hidden = shown > 0 || !books.length;
      document.getElementById('found').hidden = !hits.children.length;
      // The query lives in the URL, so a search can be reloaded or bookmarked.
      history.replaceState(null, '', q.value ? '?q=' + encodeURIComponent(q.value) : location.pathname);
    }
    q.value = new URLSearchParams(location.search).get('q') || '';
    q.addEventListener('input', search);
    document.getElementById('clear').addEventListener('click', () => { q.value = ''; search(); q.focus(); });
    if (q.value) search();
  </script>
</body>
</html>`;
}

async function serve() {
  const root = await realpath(books);
  const server = createServer(async (request, response) => {
    // Pages are always asked for again; their styles, scripts and pictures are kept five minutes, so a page turn costs one request.
    const send = (status, type, body) => { response.writeHead(status, { 'Content-Type': type, 'Cache-Control': status === 200 && !type.startsWith('text/html') ? 'max-age=300' : 'no-cache' }); response.end(body); };
    try {
      if (request.method !== 'GET' && request.method !== 'HEAD') return send(405, 'text/plain', 'Method not allowed');
      const url = request.url.split('?')[0];
      if (url === '/') return send(200, types['.html'], page(await shelf(root)));
      // Book pages name no icon, so browsers ask this origin for /favicon.ico.
      if (url === '/favicon.svg' || url === '/favicon.ico') return send(200, types['.svg'], icon);
      if (url.startsWith('/_shelf/')) {
        const style = resolve(path.join(here, '../assets/shelf'), url.slice('/_shelf'.length));
        return style ? send(200, types['.css'], await readFile(style)) : send(404, 'text/plain', 'Not found');
      }
      let file = resolve(root, url);
      if (file && url.endsWith('/')) file = path.join(file, 'index.html');
      // realpath again so a symlink inside the folder cannot point outside it.
      const real = file && await realpath(file).catch(() => null);
      if (!real || !(real === root || real.startsWith(root + path.sep))) return send(404, 'text/plain', 'Not found');
      send(200, types[path.extname(real)] || 'application/octet-stream', await readFile(real));
    } catch (error) {
      send(error.code === 'EISDIR' || error.code === 'ENOENT' ? 404 : 500, 'text/plain', error.code === 'EISDIR' || error.code === 'ENOENT' ? 'Not found' : 'Server error');
    }
  });
  const port = Number(process.env.PORT) || 4320;
  server.listen(port, '127.0.0.1', () => console.log(`The Stacks: http://127.0.0.1:${port} (${root})`));
}

// The login service reuses Agent Hub's Portless proxy, so it gets the same kind of URL.
async function service(command) {
  const hub = path.join(here, '../../../agent-hub');
  const { plist } = await import(path.join(hub, 'scripts/service.mjs'));
  const { executable } = await import(path.join(hub, 'server/config.mjs'));
  const domain = `gui/${process.getuid()}`;
  const file = path.join(home, 'Library/LaunchAgents', `${label}.plist`);
  const launch = (args) => { try { execFileSync('/bin/launchctl', args, { stdio: 'pipe' }); } catch {} };
  launch(['bootout', `${domain}/${label}`]);
  if (command === 'uninstall') { await rm(file, { force: true }); console.log('Login service removed. The books are untouched.'); return; }
  const hubPlist = await readFile(path.join(home, 'Library/LaunchAgents/dev.agent-hub.plist'), 'utf8').catch(() => null);
  if (!hubPlist) throw new Error('Agent Hub is not installed as a service; its Portless proxy is required. Run "npm run service -- install" in ai/agent-hub first.');
  const portless = executable('portless');
  if (!portless) throw new Error('Portless is missing. Install Portless before continuing.');
  const node = await realpath(process.execPath);
  const state = path.join(home, '.local/share/agent-hub/portless');
  const port = hubPlist.match(/<key>PORTLESS_PORT<\/key><string>(\d+)<\/string>/)?.[1] || '1355';
  const logs = path.join(home, '.local/share/under-the-hook/logs');
  await mkdir(logs, { recursive: true, mode: 0o700 });
  await mkdir(books, { recursive: true });
  // --funnel publishes the shelf on the public internet through Tailscale Funnel. Portless calls the tailscale CLI.
  const funnel = process.argv.includes('--funnel');
  const env = { PATH: [path.dirname(node), ...(funnel ? ['/Applications/Tailscale.app/Contents/MacOS'] : []), '/opt/homebrew/bin', '/usr/local/bin', '/usr/bin', '/bin', '/usr/sbin', '/sbin'].join(':'), PORTLESS_STATE_DIR: state, PORTLESS_PORT: port, PORTLESS_HTTPS: '0', PORTLESS_SYNC_HOSTS: '0', ...(funnel ? { TERM: 'dumb' } : {}) };
  // TERM: the Tailscale app binary acts as a CLI only when a terminal is named.
  await writeFile(file, plist(label, [node, await realpath(portless), name, ...(funnel ? ['--funnel'] : []), node, fileURLToPath(import.meta.url)], here, env, logs), { mode: 0o600 });
  execFileSync('/usr/bin/plutil', ['-lint', file], { stdio: 'pipe' });
  await new Promise((done) => setTimeout(done, 1000));
  execFileSync('/bin/launchctl', ['bootstrap', domain, file], { stdio: 'pipe' });
  console.log(`Shelf starts at login: http://${name}.localhost${port === '80' ? '' : `:${port}`}`);
  if (funnel) console.log('Public through Tailscale Funnel: the address is in the log, and in "tailscale funnel status".');
  console.log(`Logs: ${logs}`);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const command = process.argv[2];
  const run = !command ? serve() : command === 'install' || command === 'uninstall' ? service(command) : Promise.reject(new Error('Use: node library.mjs [install [--funnel]|uninstall]'));
  run.catch((error) => { console.error(error.message); process.exitCode = 1; });
}
