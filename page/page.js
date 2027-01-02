// The page of specarch document html: the tabs, the search and the view. The
// text of the page is complete without this file. When the page comes from
// specarch document html --open, it also has the ticks and the panel.
'use strict';
const root = document.documentElement;
const byId = (id) => document.getElementById(id);
const faults = [];
const part = (name, work) => { try { work(); } catch (fault) { faults.push(`${name}: ${fault.message}`); console.error(name, fault); } };
const make = (tag, given = {}, ...inside) => { const one = Object.assign(document.createElement(tag), given); one.append(...inside); return one; };
const say = (text, ...values) => values.reduce((said, value) => said.replace(/%[sd]/, () => value), text);
const DATA = JSON.parse(byId('data').textContent), WORDS = DATA.words;
const books = [...document.querySelectorAll('.book')];
root.classList.add('js');

// The address. An id is as Go's anchor() writes it: a pointer with each byte
// that a fragment cannot hold percent-encoded.
const placeOf = (id) => {
  if (!id) return null;
  let plain = id;
  try { plain = decodeURIComponent(id); } catch { /* a % that is no code */ }
  return byId(id) || byId(plain);
};
const anchor = (pointer) => [...new TextEncoder().encode(pointer)].map((c) => /[a-zA-Z0-9\-._~!$&'()*+,;=:@/?]/.test(String.fromCharCode(c)) ? String.fromCharCode(c) : `%${c.toString(16).toUpperCase().padStart(2, '0')}`).join('');
const lineOf = (place) => place.closest('tr, li, h2, h3, h4, h5, h6, p, pre, figure, blockquote') || place;

let open = null;
const show = (book) => {
  if (!book || book === open) return;
  open = book;
  for (const one of books) {
    if (one === book) one.removeAttribute('hidden'); else one.setAttribute('hidden', 'until-found');
  }
  for (const tab of document.querySelectorAll('#books a')) tab.setAttribute('aria-current', String(tab.dataset.book === book.id));
  for (const list of document.querySelectorAll('#side > ul')) list.classList.toggle('open', list.dataset.book === book.id);
};
const aim = (line, className) => {
  document.querySelectorAll(`.${className}`).forEach((one) => one.classList.remove(className));
  line.classList.add(className);
};
const go = (id) => {
  const place = placeOf(id), book = place?.closest('.book');
  if (!book) { show(open || books[0]); return; }
  show(book);
  if (place === book) { document.querySelectorAll('.aimed').forEach((one) => one.classList.remove('aimed')); scrollTo(0, 0); return; }
  const line = lineOf(place);
  aim(line, 'aimed');
  line.scrollIntoView({ block: 'start' });
};

part('tabs', () => {
  for (const book of books) book.addEventListener('beforematch', () => show(book));
  addEventListener('hashchange', () => go(location.hash.slice(1)));
  // A second click on the same address moves too.
  document.addEventListener('click', (event) => {
    const link = event.target.closest('a[href^="#"]');
    if (link && link.getAttribute('href').length > 1 && link.hash === location.hash) go(location.hash.slice(1));
  });
  const bar = byId('bar'), size = () => root.style.setProperty('--top', `${bar.offsetHeight}px`);
  new ResizeObserver(size).observe(bar);
  size();
  go(location.hash.slice(1));
});

// Each entry with entries below it gets a button that opens and closes them.
const openList = (list, on) => {
  list.hidden = !on;
  const twist = list.parentElement.querySelector(':scope > .twist');
  if (twist) { twist.setAttribute('aria-expanded', String(on)); twist.textContent = on ? '▾' : '▸'; }
};
part('levels', () => {
  for (const list of document.querySelectorAll('#side li > ul')) {
    const entry = list.parentElement, name = entry.querySelector(':scope > a');
    const twist = make('button', { type: 'button', className: 'twist' });
    twist.setAttribute('aria-label', name.textContent);
    twist.addEventListener('click', () => openList(list, list.hidden));
    entry.prepend(twist);
    openList(list, entry.classList.contains('l1'));
  }
});

part('contents', () => {
  const links = new Map([...document.querySelectorAll('#side a')].map((link) => [link.getAttribute('href').slice(1), link]));
  const seen = new IntersectionObserver((entries) => {
    const first = entries.filter((one) => one.isIntersecting)[0];
    if (!first) return;
    document.querySelectorAll('#side a[aria-current]').forEach((one) => one.removeAttribute('aria-current'));
    const here = links.get(first.target.id);
    here?.setAttribute('aria-current', 'true');
    for (let list = here?.closest('li > ul'); list; list = list.parentElement.closest('li > ul')) openList(list, true);
  }, { rootMargin: '-15% 0px -75% 0px' });
  for (const id of links.keys()) { const heading = byId(id); if (heading) seen.observe(heading); }
});

// The search looks in every book, and opens the tab of what it finds.
part('search', () => {
  let lines = null, hits = [], at = -1, asked = '', waits = 0;
  const own = (line) => line.matches('li') ? [...line.childNodes].filter((one) => !/^(UL|OL)$/.test(one.nodeName)).map((one) => one.textContent).join('')
    : [...(line.matches('tr') ? line.cells : line.matches('figure') ? line.querySelectorAll('text') : [line])].map((one) => one.textContent).join(' ');
  const plain = (text) => text.toLowerCase().replace(/\s+/g, ' ').trim();
  const find = () => {
    const words = plain(byId('search').value);
    if (words === asked) return;
    asked = words; at = -1;
    lines ||= [...document.querySelectorAll('.book :is(h2, h3, h4, h5, h6, p, tr, li, pre, blockquote, figure)')].filter((line) => !line.matches('.bookname') && !line.parentElement.closest('tr, pre, figure')).map((line) => [line, plain(own(line))]);
    hits = words ? lines.filter(([, text]) => text.includes(words)).map(([line]) => line) : [];
    document.querySelectorAll('.hit').forEach((one) => one.classList.remove('hit'));
    byId('found').textContent = !words ? '' : hits.length ? say(WORDS.found, 0, hits.length) : WORDS.none;
  };
  const step = (by) => {
    find();
    if (!hits.length) return;
    at = at < 0 ? (by > 0 ? 0 : hits.length - 1) : (at + by + hits.length) % hits.length;
    show(hits[at].closest('.book'));
    aim(hits[at], 'hit');
    hits[at].scrollIntoView({ block: 'center' });
    byId('found').textContent = say(WORDS.found, at + 1, hits.length);
  };
  byId('search').addEventListener('input', () => { clearTimeout(waits); waits = setTimeout(find, 150); });
  byId('find').addEventListener('submit', (event) => { event.preventDefault(); step(1); });
  byId('previous').addEventListener('click', () => step(-1));
});

// The view is kept in the browser of the reader, never in the project.
part('view', () => {
  const kept = () => { try { return JSON.parse(localStorage.getItem('specarch-view')) || {}; } catch { return {}; } };
  const view = { theme: '', size: 15, wide: false, side: true, panel: 380, ...kept() };
  const apply = (keep) => {
    if (view.theme === 'light' || view.theme === 'dark') root.dataset.theme = view.theme; else delete root.dataset.theme;
    view.size = Math.min(24, Math.max(11, Number(view.size) || 15));
    root.style.setProperty('--size', `${view.size}px`);
    root.toggleAttribute('data-wide', Boolean(view.wide));
    root.toggleAttribute('data-noside', !view.side);
    view.panel = Math.round(Math.min(900, Math.max(240, Number(view.panel) || 380)));
    // A narrow window shows a narrower panel and leaves room for the text; the kept width stays.
    const shown = Math.round(Math.max(240, Math.min(view.panel, innerWidth * 0.7, innerWidth - (view.side ? 300 : 0) - 320)));
    root.style.setProperty('--panelwidth', `${shown}px`);
    byId('panelgrip')?.setAttribute('aria-valuenow', shown);
    byId('theme').value = root.dataset.theme || '';
    byId('wide').setAttribute('aria-pressed', String(Boolean(view.wide)));
    byId('sidebutton').setAttribute('aria-pressed', String(Boolean(view.side)));
    if (keep) try { localStorage.setItem('specarch-view', JSON.stringify(view)); } catch { /* the browser keeps nothing for this page */ }
  };
  byId('theme').addEventListener('change', (event) => { view.theme = event.target.value; apply(true); });
  byId('smaller').addEventListener('click', () => { view.size -= 1; apply(true); });
  byId('larger').addEventListener('click', () => { view.size += 1; apply(true); });
  byId('wide').addEventListener('click', () => { view.wide = !view.wide; apply(true); });
  byId('sidebutton').addEventListener('click', () => { view.side = !view.side; apply(true); });
  const grip = byId('panelgrip'); // a template of a person may have none
  if (grip) {
    const wide = (width) => { view.panel = width; apply(true); };
    grip.addEventListener('pointerdown', (event) => {
      if (event.button) return;
      grip.setPointerCapture(event.pointerId);
      document.body.classList.add('dragged'); grip.classList.add('dragged');
    });
    grip.addEventListener('pointermove', (event) => { if (grip.classList.contains('dragged')) wide(innerWidth - event.clientX); });
    for (const end of ['pointerup', 'pointercancel']) grip.addEventListener(end, () => { document.body.classList.remove('dragged'); grip.classList.remove('dragged'); });
    grip.addEventListener('dblclick', () => wide(380));
    grip.addEventListener('keydown', (event) => { const step = { ArrowLeft: 16, ArrowRight: -16 }[event.key]; if (step) { event.preventDefault(); wide(view.panel + step); } });
  }
  apply(false);
});

// From here on: only a page that specarch document html --open serves.
const ask = async (path, body) => {
  let answer;
  try {
    answer = await fetch(path, body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  } catch (fault) { throw new Error(say(WORDS.noAnswer, fault.message)); }
  const text = await answer.text();
  let found = null;
  try { found = JSON.parse(text); } catch { /* no JSON: the text is the reason */ }
  if (!answer.ok) throw new Error(found?.error || `${path}: HTTP ${answer.status}: ${text.slice(0, 300)}`);
  return found;
};
const tell = (text) => { byId('notice').textContent = text; byId('notice').hidden = !text; };

if (root.dataset.mode === 'served') part('service', () => {
  let state = null, trouble = '';
  const boxes = new Map(); // the name of a line -> its boxes, one for each book that shows it
  const digests = new Map([...Object.entries(DATA.elements).map(([id, [, digest]]) => [id, digest]), ...Object.entries(DATA.lines)]);
  const box = (name, line, before) => {
    const one = make('input', { type: 'checkbox', className: 'tick' });
    one.dataset.name = name;
    line.insertBefore(one, before);
    boxes.set(name, [...(boxes.get(name) || []), one]);
  };
  for (const id of Object.keys(DATA.elements)) { const place = byId(id); if (place) box(id, place.parentElement, place.nextSibling); }
  for (const line of document.querySelectorAll('[data-line]')) if (DATA.lines[line.dataset.line]) box(line.dataset.line, line, line.firstChild);

  const draw = () => {
    let done = 0;
    for (const [name, all] of boxes) {
      const ticks = state.ticks[name] || [], good = ticks.filter((one) => one.text === digests.get(name)), old = ticks.filter((one) => one.text !== digests.get(name));
      if (good.length) done += 1;
      const who = [...good.map((one) => say(WORDS.checked, `${one.name} (${one.by})`, one.at)), ...old.map((one) => say(WORDS.changed, `${one.name} (${one.by})`, one.at))].join('\n');
      for (const one of all) {
        one.checked = good.length > 0;
        one.disabled = !state.can;
        one.classList.toggle('changed', !good.length && old.length > 0);
        one.title = [DATA.elements[name]?.[0] || name, who || (state.can ? WORDS.tick : state.why)].join('\n');
        one.setAttribute('aria-label', one.title);
      }
    }
    byId('progress').textContent = say(WORDS.progress, done, boxes.size);
    // A mark for a line that the page does not have stays in its file. The
    // panel shows each one whole, so that none is lost from sight.
    const lost = Object.entries(state.ticks).filter(([name]) => !boxes.has(name)).flatMap(([name, ticks]) => ticks.map((one) => [one.at, one.by, one.name, one.text, name]));
    if (byId('lost')) { // a template of a person may have no place for the list
      byId('lost').hidden = !lost.length;
      byId('lostlist').replaceChildren(...lost.sort().map((cells) => make('tr', {}, ...cells.map((text) => make('td', { textContent: text })))));
    }
    tell([trouble, state.fault && say(WORDS.stale, state.fault), lost.length && say(WORDS.oldMarks, lost.length, state.file)].filter(Boolean).join('\n'));
  };
  const read = async () => {
    try {
      const next = await ask('state');
      if (state && next.version !== state.version) { location.reload(); return; }
      state = next;
      if (trouble.startsWith(WORDS.noAnswer.split('%s')[0])) trouble = '';
    } catch (fault) { trouble = fault.message; }
    if (state) draw(); else tell(trouble);
  };
  document.addEventListener('change', async (event) => {
    if (!event.target.matches('.tick')) return;
    const name = event.target.dataset.name;
    try {
      trouble = '';
      state = await ask('tick', { name, on: event.target.checked, text: digests.get(name) });
    } catch (fault) { trouble = say(WORDS.notSaved, fault.message); }
    draw();
  });
  byId('nextopen').addEventListener('click', () => {
    const all = [...document.querySelectorAll('.tick')], left = all.filter((one) => !one.checked);
    if (!left.length) return;
    const top = byId('bar').offsetHeight + 40, here = left.find((one) => one.closest('.book') === open && one.getBoundingClientRect().top > top)
      || left.find((one) => books.indexOf(one.closest('.book')) > books.indexOf(open)) || left[0];
    show(here.closest('.book'));
    aim(lineOf(here), 'aimed');
    lineOf(here).scrollIntoView({ block: 'start' });
  });

  const panel = (on) => {
    byId('panel').hidden = !on;
    if (byId('panelgrip')) byId('panelgrip').hidden = !on;
    root.toggleAttribute('data-panel', on);
    byId('panelbutton').setAttribute('aria-expanded', String(on));
    byId('panelbutton').textContent = on ? WORDS.hidePanel : WORDS.showPanel;
  };
  byId('panelbutton').addEventListener('click', () => panel(byId('panel').hidden));

  // The entry of a problem, or the deepest one the page shows that holds it.
  const entry = (pointer) => {
    for (let at = pointer; at; at = at.slice(0, at.lastIndexOf('/'))) if (byId(anchor(at))) return anchor(at);
    return '';
  };
  const fault = (text) => make('p', { className: 'error', textContent: text });
  byId('validate').addEventListener('click', async () => {
    panel(true);
    const out = byId('result');
    out.replaceChildren(say(WORDS.running, 'validate'));
    try {
      const { diagnostics } = await ask('validate', {});
      const count = (severity) => diagnostics.filter((one) => one.severity === severity).length;
      const line = (one) => {
        const to = entry(one.path || ''), where = `${one.file}:${one.line}`;
        return make('li', { className: one.severity }, `${one.severity}: ${one.rule}: ${one.message} `, to ? make('a', { href: `#${to}`, textContent: where }) : where);
      };
      out.replaceChildren(make('p', { className: diagnostics.length ? '' : 'clean', textContent: diagnostics.length ? say(WORDS.counts, count('error'), count('warning')) : WORDS.clean }), make('ul', {}, ...diagnostics.map(line)));
    } catch (reason) { out.replaceChildren(fault(reason.message)); }
  });

  const tools = async () => {
    for (const tool of (await ask('tools')).tools) {
      if (tool.name === 'validate') continue;
      const given = Object.entries(tool.inputSchema.properties || {}), must = tool.inputSchema.required || [];
      const field = ([name, schema]) => {
        const input = schema.type === 'boolean' ? make('input', { type: 'checkbox' }) : make('input', { type: 'text', required: must.includes(name) && name !== 'paths' && name !== 'folder', placeholder: name === 'paths' || name === 'folder' ? '.' : '' });
        input.name = name;
        input.title = schema.description || '';
        return make('label', {}, `${name} `, input);
      };
      const form = make('form', {}, ...given.map(field), make('button', { type: 'submit', textContent: WORDS.run }));
      form.addEventListener('submit', async (event) => {
        event.preventDefault();
        const inputs = {};
        for (const [name, schema] of given) {
          const input = form.elements[name];
          if (schema.type === 'boolean') { if (input.checked) inputs[name] = true; continue; }
          const text = input.value.trim() || input.placeholder;
          if (text) inputs[name] = schema.type === 'array' ? text.split(',').map((one) => one.trim()) : schema.type === 'integer' ? Number(text) : text;
        }
        const out = byId('answer');
        out.replaceChildren(say(WORDS.running, tool.name));
        try {
          const answer = await ask('run', { tool: tool.name, inputs });
          out.replaceChildren(make('h3', { textContent: tool.name }), make('pre', { className: answer.isError ? 'error' : '', textContent: answer.text }));
        } catch (reason) { out.replaceChildren(fault(reason.message)); }
        out.scrollIntoView({ block: 'nearest' });
      });
      byId('tools').append(make('details', {}, make('summary', { textContent: tool.title ? `${tool.name}: ${tool.title}` : tool.name }), form));
    }
  };
  tools().catch((reason) => byId('tools').replaceChildren(fault(reason.message)));
  read();
  setInterval(read, 2000);
});

part('books', () => { if (!books.length || !open) throw new Error('no book is shown'); });
root.dataset.drawn = faults.length ? faults.join(' | ') : 'yes';
if (faults.length) tell(faults.join('\n'));
