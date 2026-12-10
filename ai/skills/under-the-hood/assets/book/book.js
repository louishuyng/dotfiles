// under-the-hood book runtime. Copied verbatim into every book; do not edit a copy.
// Contract: references/diagrams.md. Without this script every page still shows
// the whole diagram and every step as a numbered list.
// It loads in <head> without defer: the theme must be set before the first paint,
// or a reader on the other theme sees a flash on every page turn.
(() => {
  'use strict';
  const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const SVG = 'http://www.w3.org/2000/svg';
  let activeTrace = null;

  // Words this script puts on the page, in the language of <html lang>.
  const vi = document.documentElement.lang === 'vi';
  const t = vi
    ? { back: '← Lùi', next: 'Tiếp →', step: (n, of) => `Bước ${n} / ${of}`, resume: 'Đọc tiếp', contents: 'Mục lục', cover: 'Bìa', shelf: 'Kệ sách', light: 'Nền sáng', dark: 'Nền tối', other: 'English' }
    : { back: '← Back', next: 'Next →', step: (n, of) => `Step ${n} of ${of}`, resume: 'Continue reading', contents: 'Contents', cover: 'Cover', shelf: 'Shelf', light: 'Light', dark: 'Dark', other: 'Tiếng Việt' };

  // The theme follows the system until the reader picks one. The shelf shares the key.
  const root = document.documentElement;
  const scheme = () => root.dataset.theme || (matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark');
  try { const saved = localStorage.getItem('under-the-hood:theme'); if (saved === 'light' || saved === 'dark') root.dataset.theme = saved; } catch { /* storage blocked: system theme */ }
  document.querySelector('meta[name="color-scheme"]')?.setAttribute('content', 'light dark');

  // Everything below needs the page's own markup.
  const start = () => {

  const refs = (step) => (step.dataset.on || '').split(/\s+/).filter(Boolean);

  function setupTrace(figure) {
    const svg = figure.querySelector('svg');
    const steps = [...figure.querySelectorAll('.steps > li')];
    if (!svg || steps.length < 2) return null;
    const build = figure.dataset.trace === 'build';

    // An element no step names is the shared frame: it never dims.
    const firstSeen = new Map();
    steps.forEach((step, index) => refs(step).forEach((id) => {
      if (!firstSeen.has(id)) firstSeen.set(id, index);
    }));
    const parts = [...firstSeen.keys()].map((id) => svg.querySelector('#' + CSS.escape(id))).filter(Boolean);
    parts.forEach((part) => part.setAttribute('data-ref', ''));

    const token = document.createElementNS(SVG, 'circle');
    token.setAttribute('r', '5');
    token.setAttribute('class', 'token');
    token.setAttribute('aria-hidden', 'true');
    token.style.display = 'none';
    svg.append(token);

    const controls = document.createElement('div');
    controls.className = 'trace-controls';
    const button = (label, className) => {
      const el = document.createElement('button');
      el.type = 'button';
      el.textContent = label;
      el.className = className;
      controls.append(el);
      return el;
    };
    const prev = button(t.back, 'prev');
    const status = document.createElement('span');
    status.className = 'meta';
    status.setAttribute('role', 'status');
    controls.append(status);
    const next = button(t.next, 'next');
    figure.querySelector('.steps').before(controls);

    let index = 0;
    let frame = 0;

    function travel(edge) {
      cancelAnimationFrame(frame);
      token.style.display = 'none';
      if (reduceMotion || !edge || typeof edge.getTotalLength !== 'function') return;
      const length = edge.getTotalLength();
      const started = performance.now();
      token.style.display = '';
      const tick = (now) => {
        const progress = Math.min((now - started) / 700, 1);
        const eased = 1 - Math.pow(1 - progress, 3);
        const point = edge.getPointAtLength(length * eased);
        token.setAttribute('cx', point.x);
        token.setAttribute('cy', point.y);
        if (progress < 1) frame = requestAnimationFrame(tick);
        else token.style.display = 'none';
      };
      frame = requestAnimationFrame(tick);
    }

    function show(target, animate) {
      index = Math.max(0, Math.min(steps.length - 1, target));
      const on = new Set(refs(steps[index]));
      parts.forEach((part) => {
        const isOn = on.has(part.id);
        part.classList.toggle('on', isOn);
        part.classList.toggle('not-yet', build && firstSeen.get(part.id) > index);
        part.classList.toggle('off', !isOn && !(build && firstSeen.get(part.id) <= index));
      });
      steps.forEach((step, i) => step.classList.toggle('on', i === index));
      status.textContent = t.step(index + 1, steps.length);
      prev.disabled = index === 0;
      next.disabled = index === steps.length - 1;
      if (animate) travel(parts.find((part) => on.has(part.id) && part.classList.contains('edge')));
    }

    const trace = { step: (delta) => show(index + delta, delta > 0) };
    prev.addEventListener('click', () => trace.step(-1));
    next.addEventListener('click', () => trace.step(1));
    figure.addEventListener('pointerdown', () => { activeTrace = trace; });
    figure.addEventListener('focusin', () => { activeTrace = trace; });

    show(0, false);
    figure.classList.add('is-live');
    return trace;
  }

  const traces = [...document.querySelectorAll('[data-trace]')].map(setupTrace).filter(Boolean);
  activeTrace = traces[0] || null;

  document.addEventListener('keydown', (event) => {
    if (!activeTrace || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    if (event.target.closest('input, textarea, select, [contenteditable]')) return;
    if (event.key === 'ArrowRight') activeTrace.step(1);
    else if (event.key === 'ArrowLeft') activeTrace.step(-1);
    else return;
    event.preventDefault();
  });

  // The reader's place, as an e-reader keeps it: the last page and how far down it, in this browser only.
  const key = 'under-the-hood:' + (root.dataset.book || '') + ':at';
  const page = location.pathname.split('/').pop();
  let at = null;
  try { at = JSON.parse(localStorage.getItem(key)); } catch { /* storage blocked: no place kept */ }
  const depth = () => Math.max(document.documentElement.scrollHeight - innerHeight, 1);
  if (page && page !== 'index.html') {
    if (at && at.page === page && at.y && !location.hash) scrollTo({ top: at.y * depth(), behavior: 'instant' });
    let timer = 0;
    const keep = () => { try { localStorage.setItem(key, JSON.stringify({ page, y: scrollY / depth() })); } catch { /* same */ } };
    addEventListener('scroll', () => { clearTimeout(timer); timer = setTimeout(keep, 250); }, { passive: true });
    addEventListener('pagehide', keep);
    keep();
  }
  // The cover offers the way back to that place.
  const progress = document.querySelector('[data-progress]');
  if (progress && at && typeof at.page === 'string' && /^[\w.-]+\.html$/.test(at.page)) {
    const chapter = [...document.querySelectorAll('.toc a')].find((link) => link.getAttribute('href') === at.page);
    chapter?.classList.add('at');
    const resume = document.createElement('a');
    resume.href = at.page;
    const title = chapter?.cloneNode(true);
    title?.querySelectorAll('.meta').forEach((answer) => answer.remove());
    resume.textContent = t.resume + (title ? ': ' + title.textContent.trim() : '');
    progress.replaceChildren(resume);
    progress.hidden = false;
  }

  // Fetch the next page before the reader asks: the pager at once, any other page of the book on hover.
  if (HTMLScriptElement.supports?.('speculationrules')) {
    const rules = document.createElement('script');
    rules.type = 'speculationrules';
    rules.textContent = JSON.stringify({ prefetch: [
      { where: { selector_matches: '.pager a' }, eagerness: 'eager' },
      { where: { href_matches: '/*.html' }, eagerness: 'moderate' },
    ] });
    document.head.append(rules);
  }

  const moved = () => root.classList.toggle('scrolled', scrollY > 8);
  addEventListener('scroll', moved, { passive: true });
  moved();

  // The bar's controls. Every string below is a constant of this file, so innerHTML is safe here.
  const bar = document.querySelector('.bar');
  const tools = bar?.querySelector('nav');
  const flags = {
    en: '<svg class="flag" viewBox="0 0 60 42" aria-hidden="true"><rect width="60" height="42" fill="#012169"/><path d="M0 0l60 42M60 0L0 42" stroke="#fff" stroke-width="8"/><path d="M0 0l60 42M60 0L0 42" stroke="#c8102e" stroke-width="3"/><path d="M30 0v42M0 21h60" stroke="#fff" stroke-width="14"/><path d="M30 0v42M0 21h60" stroke="#c8102e" stroke-width="8"/></svg>',
    vi: '<svg class="flag" viewBox="0 0 60 42" aria-hidden="true"><rect width="60" height="42" fill="#da251d"/><path fill="#ff0" d="M30 8.5l2.9 8.9h9.4l-7.6 5.5 2.9 8.9-7.6-5.5-7.6 5.5 2.9-8.9-7.6-5.5h9.4z"/></svg>',
  };
  const names = { en: 'English', vi: 'Tiếng Việt' };
  if (tools) {
    const theme = tools.appendChild(document.createElement('button'));
    theme.type = 'button';
    theme.className = 'tool';
    const label = () => {
      const dark = scheme() === 'dark';
      theme.setAttribute('aria-label', dark ? t.light : t.dark);
      theme.title = dark ? t.light : t.dark;
      theme.innerHTML = dark
        ? '<svg viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="3"/><path d="M8 1v1.5M8 13.5V15M1 8h1.5M13.5 8H15M3 3l1.1 1.1M11.9 11.9L13 13M3 13l1.1-1.1M11.9 4.1L13 3"/></svg>'
        : '<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M13.5 9.5A6 6 0 0 1 6.5 2.5a6 6 0 1 0 7 7z"/></svg>';
    };
    label();
    theme.addEventListener('click', () => {
      root.dataset.theme = scheme() === 'dark' ? 'light' : 'dark';
      try { localStorage.setItem('under-the-hood:theme', root.dataset.theme); } catch { /* lasts for this page only */ }
      label();
    });

    // The other language is the same page in vi/, or one folder up from it. Offered only if it exists.
    const inVi = /\/vi\/[^/]*$/.test(location.pathname);
    const here = vi ? 'vi' : 'en';
    const there = vi ? 'en' : 'vi';
    const other = (inVi ? '../' : 'vi/') + (page || 'index.html');
    if (location.protocol.startsWith('http')) {
      // One answer for the whole folder: an edition holds every page or none.
      const twin = 'under-the-hood:twin:' + location.pathname.replace(/[^/]*$/, '');
      let known = null;
      try { known = sessionStorage.getItem(twin); } catch { /* asked again on each page */ }
      (known ? Promise.resolve(known === '1') : fetch(other, { method: 'HEAD' }).then((response) => {
        try { sessionStorage.setItem(twin, response.ok ? '1' : '0'); } catch { /* same */ }
        return response.ok;
      })).then((exists) => {
        if (!exists) return;
        // The reader's language is kept in this browser; a page in the other one moves over.
        let wanted = null;
        try { wanted = localStorage.getItem('under-the-hood:lang'); } catch { /* storage blocked: no memory */ }
        if (wanted === there) { location.replace(other + location.hash); return; }
        const menu = document.createElement('details');
        menu.className = 'lang';
        const summary = menu.appendChild(document.createElement('summary'));
        summary.className = 'tool';
        summary.setAttribute('aria-label', names[here]);
        summary.innerHTML = flags[here] + '<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4 6l4 4 4-4"/></svg>';
        const list = menu.appendChild(document.createElement('ul'));
        for (const [code, href] of [[here, page || 'index.html'], [there, other]]) {
          const link = list.appendChild(document.createElement('li')).appendChild(document.createElement('a'));
          link.href = href;
          link.lang = link.hreflang = code;
          link.innerHTML = flags[code];
          link.append(names[code]);
          if (code === here) link.setAttribute('aria-current', 'true');
          link.addEventListener('click', () => { try { localStorage.setItem('under-the-hood:lang', code); } catch { /* same */ } });
        }
        theme.before(menu);
        document.addEventListener('click', (event) => { if (!menu.contains(event.target)) menu.open = false; });
        menu.addEventListener('keydown', (event) => { if (event.key === 'Escape') { menu.open = false; summary.focus(); } });
      }).catch(() => { /* no translation */ });

      // Back to the shelf that serves this folder, under the shelf's own mark. A book opened as a file has none.
      const home = document.createElement('a');
      home.className = 'home';
      home.href = inVi ? '../../vi/' : '../';
      home.title = t.shelf;
      home.innerHTML = '<svg viewBox="0 0 64 64" aria-hidden="true"><defs><linearGradient id="shelf-mark" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#3b9eff"/><stop offset="1" stop-color="#0ac7b4"/></linearGradient></defs><rect width="64" height="64" rx="15" fill="url(#shelf-mark)"/><rect x="13" y="20" width="10" height="28" rx="2.5" fill="#fff" fill-opacity=".95"/><rect x="25" y="13" width="10" height="35" rx="2.5" fill="#fff" fill-opacity=".7"/><rect x="39" y="18" width="10" height="30" rx="2.5" fill="#fff" fill-opacity=".45" stroke="#fff" stroke-opacity=".85" stroke-width="1.2" transform="rotate(-14 49 48)"/><rect x="9" y="48" width="46" height="4.5" rx="2.25" fill="#fff"/></svg><span></span>';
      home.lastChild.textContent = t.shelf;
      bar.prepend(home);
    }
  }

  // Colour for code. One pass over the text of each <pre>; .out lines stay as they are.
  const token = /(\/\/.*|\/\*[\s\S]*?\*\/|(?<![\w$])#(?![\w]*\()[ !].*)|(`(?:\\.|[^`\\])*`|'(?:\\.|[^'\\\n])*'|"(?:\\.|[^"\\\n])*")|\b(const|let|var|function|return|if|else|for|while|do|break|continue|switch|case|default|new|class|extends|import|export|from|async|await|try|catch|finally|throw|typeof|instanceof|in|of|null|undefined|true|false|this)\b|\b(\d[\d_.]*(?:e[+-]?\d+)?|0[xb][\da-f]+)\b|([A-Za-z_$][\w$]*)(?=\()/gi;
  for (const block of document.querySelectorAll('pre')) {
    const walker = document.createTreeWalker(block, NodeFilter.SHOW_TEXT);
    const texts = [];
    while (walker.nextNode()) if (!walker.currentNode.parentElement.closest('.out')) texts.push(walker.currentNode);
    for (const text of texts) {
      const parts = [];
      let last = 0;
      for (const match of text.data.matchAll(token)) {
        const kind = match[1] ? 'c' : match[2] ? 's' : match[3] ? 'k' : match[4] ? 'n' : 'f';
        // Keywords are case-sensitive; the flag is there for hex digits and exponents.
        if (kind === 'k' && match[0] !== match[0].toLowerCase()) continue;
        parts.push(text.data.slice(last, match.index));
        const span = document.createElement('span');
        span.className = kind;
        span.textContent = match[0];
        parts.push(span);
        last = match.index + match[0].length;
      }
      if (parts.length) text.replaceWith(...parts, text.data.slice(last));
    }
  }

  // Contents beside every page but the cover. The cover's contents are the one
  // source. This needs http: a page opened as a file cannot read its neighbour,
  // and then shows no sidebar. The pager and the cover still navigate.
  if (bar && page && page !== 'index.html') {
    const build = (html) => {
      const cover = new DOMParser().parseFromString(html, 'text/html');
      const contents = cover.querySelector('.contents');
      if (!contents) return;
      const side = document.createElement('details');
      side.className = 'side';
      side.appendChild(document.createElement('summary')).textContent = t.contents;
      const nav = side.appendChild(document.createElement('nav'));
      nav.setAttribute('aria-label', t.contents);
      let list = nav.appendChild(document.createElement('ol'));
      let number = 0;
      const add = (href, text, numbered) => {
        const link = list.appendChild(document.createElement('li')).appendChild(document.createElement('a'));
        link.href = href;
        const n = link.appendChild(document.createElement('span'));
        n.className = 'n';
        if (numbered) n.textContent = String(++number).padStart(2, '0');
        link.append(text);
        if (href === page) link.setAttribute('aria-current', 'page');
      };
      add('index.html', t.cover);
      for (const part of contents.children) {
        if (part.matches('h3')) {
          nav.appendChild(document.createElement('p')).textContent = part.textContent;
          nav.lastChild.className = 'meta';
          list = nav.appendChild(document.createElement('ol'));
        }
        for (const link of part.querySelectorAll('a[href]')) {
          const question = link.cloneNode(true);
          question.querySelectorAll('.meta').forEach((answer) => answer.remove());
          add(link.getAttribute('href'), question.textContent.trim(), Boolean(link.closest('.toc')));
        }
      }
      document.body.classList.add('has-side');
      bar.after(side);
      const wide = matchMedia('(min-width: 1200px)');
      const sync = () => { side.open = wide.matches; };
      sync();
      wide.addEventListener('change', sync);
      side.querySelector('[aria-current]')?.scrollIntoView({ block: 'nearest', behavior: 'instant' });
    };
    // Kept for the tab's lifetime, so the contents are there on the first paint of the next page.
    const toc = 'under-the-hood:toc:' + location.pathname.replace(/[^/]*$/, '');
    let cached = null;
    try { cached = sessionStorage.getItem(toc); } catch { /* fetched on each page */ }
    if (cached) build(cached);
    else fetch('index.html').then((response) => (response.ok ? response.text() : Promise.reject())).then((html) => {
      try { sessionStorage.setItem(toc, html); } catch { /* same */ }
      build(html);
    }).catch(() => { /* no cover within reach: no sidebar */ });
  }
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
