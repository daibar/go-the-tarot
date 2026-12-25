// The page round the card table: buttons, words, sound, and drawing the
// characters the Go side picks. The deck and the save are in reading.js.
(() => {
  'use strict';
  const T = window.Tarot, $ = (id) => document.getElementById(id);
  const MONO = '"DejaVu Sans Mono", Menlo, Consolas, "Courier New", monospace';
  const canvas = $('table'), calm = matchMedia('(prefers-reduced-motion: reduce)');
  const now = () => performance.now() / 1000;
  let go = null, cells = null, painter = null, cols = 0, rows = 0, cw = 0, ch = 0, moving = false, frameAt = 0, cost = 0;

  // what is on the table: a reading, or one card of the deck, or nothing but the menu
  let reading = null, deck = null, held = -1, kind = 'guide';
  let reversals = true, trumps = 1, courts = 1, sound = T.get('sound') !== 'off';

  // --- drawing ---------------------------------------------------------------------------------
  const VERT = 'attribute vec2 p; void main() { gl_Position = vec4(p, 0.0, 1.0); }';
  const FRAG = `precision highp float;
    uniform sampler2D cells, atlas; uniform vec2 grid, cell; uniform float high;
    void main() {
      vec2 at = vec2(gl_FragCoord.x, high - gl_FragCoord.y) / cell, c = floor(at);
      vec4 v = texture2D(cells, (c + 0.5) / grid);
      float g = floor(v.r * 255.0 + 0.5) - 32.0;
      float ink = g < 0.5 ? 0.0 : texture2D(atlas, vec2((g + at.x - c.x) / 95.0, at.y - c.y)).r;
      gl_FragColor = vec4(v.gba * min(1.0, ink + 0.17), 1.0);   // the character over a faint wash of its colour
    }`;

  // one rectangle: the graphics chip looks up every cell's character and colour
  function glPainter(gl) {
    let cellTex, prog;
    const texture = (unit) => {
      const t = gl.createTexture();
      gl.activeTexture(gl.TEXTURE0 + unit); gl.bindTexture(gl.TEXTURE_2D, t);
      for (const k of [gl.TEXTURE_MIN_FILTER, gl.TEXTURE_MAG_FILTER]) gl.texParameteri(gl.TEXTURE_2D, k, gl.NEAREST);
      for (const k of [gl.TEXTURE_WRAP_S, gl.TEXTURE_WRAP_T]) gl.texParameteri(gl.TEXTURE_2D, k, gl.CLAMP_TO_EDGE);
      return t;
    };
    function build() {
      prog = gl.createProgram();
      for (const [type, src] of [[gl.VERTEX_SHADER, VERT], [gl.FRAGMENT_SHADER, FRAG]]) {
        const sh = gl.createShader(type);
        gl.shaderSource(sh, src); gl.compileShader(sh); gl.attachShader(prog, sh);
      }
      gl.linkProgram(prog);
      if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) return false;
      gl.useProgram(prog);
      gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
      gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
      const p = gl.getAttribLocation(prog, 'p');
      gl.enableVertexAttribArray(p); gl.vertexAttribPointer(p, 2, gl.FLOAT, false, 0, 0);
      gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1);
      cellTex = texture(0); texture(1);
      gl.uniform1i(gl.getUniformLocation(prog, 'cells'), 0); gl.uniform1i(gl.getUniformLocation(prog, 'atlas'), 1);
      return true;
    }
    if (!build()) return null;
    canvas.addEventListener('webglcontextlost', (e) => e.preventDefault());
    canvas.addEventListener('webglcontextrestored', () => { if (build()) resize(); });
    return {
      fit(atlas) {
        gl.viewport(0, 0, canvas.width, canvas.height);
        gl.activeTexture(gl.TEXTURE1); gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, atlas);
        const at = (n) => gl.getUniformLocation(prog, n);
        gl.uniform2f(at('grid'), cols, rows); gl.uniform2f(at('cell'), cw, ch); gl.uniform1f(at('high'), canvas.height);
      },
      paint() {
        gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, cellTex);
        gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, cols, rows, 0, gl.RGBA, gl.UNSIGNED_BYTE, cells);
        gl.drawArrays(gl.TRIANGLES, 0, 3);
      },
    };
  }

  // the same picture without WebGL: slower, one character at a time
  function plainPainter(ctx) {
    const tint = document.createElement('canvas'), tctx = tint.getContext('2d');
    let tdata, atlas;
    return {
      slow: true,
      fit(a) { atlas = a; tint.width = cols; tint.height = rows; tdata = tctx.createImageData(cols, rows); tdata.data.fill(255); },
      paint() {
        ctx.globalCompositeOperation = 'source-over'; ctx.imageSmoothingEnabled = false;
        ctx.fillStyle = '#000'; ctx.fillRect(0, 0, canvas.width, canvas.height);
        const td = tdata.data;
        for (let r = 0, i = 0; r < rows; r++) {
          for (let c = 0; c < cols; c++, i += 4) {
            td[i] = cells[i + 1]; td[i + 1] = cells[i + 2]; td[i + 2] = cells[i + 3];
            const g = cells[i] - 32;
            if (g > 0) ctx.drawImage(atlas, g * cw, 0, cw, ch, c * cw, r * ch, cw, ch);
          }
        }
        tctx.putImageData(tdata, 0, 0);
        ctx.globalCompositeOperation = 'multiply'; ctx.drawImage(tint, 0, 0, cols * cw, rows * ch);
        ctx.globalCompositeOperation = 'lighter'; ctx.globalAlpha = 0.17; ctx.drawImage(tint, 0, 0, cols * cw, rows * ch);
        ctx.globalAlpha = 1;
      },
    };
  }

  function choosePainter() {
    if (!/[?&]plain\b/.test(location.search)) {
      const gl = canvas.getContext('webgl', { alpha: false, antialias: false, depth: false });
      const p = gl && glPainter(gl);
      if (p) return p;
      if (gl) { location.replace('?plain'); return null; }   // a canvas can't change its mind
    }
    return plainPainter(canvas.getContext('2d', { alpha: false }));
  }

  const beside = () => innerWidth >= 640 && innerWidth > innerHeight;   // room for the words next to the card
  function resize() {
    const w = innerWidth, h = innerHeight, dpr = Math.min(devicePixelRatio || 1, 3);
    canvas.width = Math.round(w * dpr); canvas.height = Math.round(h * dpr);
    // whole device pixels per cell keep the glyphs crisp
    const across = Math.max(3.2, Math.min(4.4, Math.sqrt(w * h) / 250)) * (painter.slow ? 1.8 : 1);
    cw = Math.max(3, Math.round(across * dpr)); ch = Math.round(cw * 1.5);
    cols = Math.ceil(canvas.width / cw); rows = Math.ceil(canvas.height / ch);
    // the words, the card in the hand, and the table share the space above the bar
    const top = 52, low = h - 128, words = $('words').style;
    let hand;
    if (beside()) {
      const card = Math.min(w * 0.5, (low + 60 - top) * 7 / 12 + 30), room = Math.min(560, w - card - 40), x = Math.max(10, (w - card - room - 20) / 2);
      hand = [x, top - 12, card, low - top + 14];
      Object.assign(words, { left: x + card + 16 + 'px', top: top + 'px', width: room + 'px', height: low - top + 'px' });
    } else {
      const split = top + (low - top) * 0.56;
      hand = [6, top - 6, w - 12, split - top];
      Object.assign(words, { left: '10px', top: split + 4 + 'px', width: w - 20 + 'px', height: low - split - 4 + 'px' });
    }
    const inCells = ([x, y, a, b]) => [x * dpr / cw, y * dpr / ch, a * dpr / cw, b * dpr / ch];
    cells = go.resize(cols, rows, ch / cw, inCells([0, 0, w, h - 122]), inCells(hand));
    const atlas = document.createElement('canvas'); atlas.width = cw * 95; atlas.height = ch;
    const g = atlas.getContext('2d');
    g.fillStyle = '#000'; g.fillRect(0, 0, atlas.width, ch);
    g.fillStyle = '#fff'; g.textAlign = 'center'; g.textBaseline = 'middle';
    g.font = '700 ' + Math.round(ch * 0.98) + 'px ' + MONO;
    for (let i = 1; i < 95; i++) {
      g.save(); g.beginPath(); g.rect(i * cw, 0, cw, ch); g.clip();
      g.fillText(String.fromCharCode(32 + i), (i + 0.5) * cw, ch * 0.54); g.restore();
    }
    painter.fit(atlas);
    frameAt = 0; names();
  }

  // the places of a worldbuilding spread, each under its card with the deck it draws from
  function names() {
    const on = reading && reading.spread === 'worldbuilding' && held < 0;
    $('names').hidden = !on;
    if (!on) return;
    const k = innerWidth / canvas.width, u = go.under(), px = (v) => v * k + 'px';
    $('names').style.setProperty('--w', px(u.w * cw));
    $('names').replaceChildren(...T.spreadOf(reading).positions.map((p, i) => {
      const d = document.createElement('div'), s = document.createElement('span');
      d.style.left = px(u.at[i][0] * cw); d.style.top = `calc(${px(u.at[i][1] * ch)} + 3px)`; d.style.width = px(u.w * cw);
      s.textContent = p.deck; d.append(T.place(p), s);
      return d;
    }));
  }

  function tick(ms) {
    requestAnimationFrame(tick);
    if (deck && deck.pace && !document.hidden && ms > deck.due) leaf(1);
    // cards move at up to 40 frames a second; the quiet table needs far fewer
    if (document.hidden || ms - frameAt < Math.max(moving ? 24 : calm.matches ? 480 : 90, cost * 3)) return;
    frameAt = ms;
    const began = performance.now();
    moving = go.frame(now());
    painter.paint();
    cost = Math.min(400, performance.now() - began);   // a slow device draws less often, and stays quick to the touch
  }
  const stir = () => { moving = true; };

  // --- sound: all made on the spot ----------------------------------------------------------------
  let ac = null, out = null, noise = null;
  function wake() {
    if (!sound) return;
    if (ac) { if (ac.state !== 'running') ac.resume(); return; }
    const AC = window.AudioContext || window.webkitAudioContext;
    if (!AC) return;
    ac = new AC(); out = ac.createGain(); out.gain.value = 0.8; out.connect(ac.destination);
    noise = ac.createBuffer(1, ac.sampleRate * 4, ac.sampleRate);
    const d = noise.getChannelData(0);
    for (let i = 0; i < d.length; i++) d[i] = Math.random() * 2 - 1;
    const src = ac.createBufferSource(), low = ac.createBiquadFilter(), g = ac.createGain(), slow = ac.createOscillator(), deep = ac.createGain();
    src.buffer = noise; src.loop = true; low.type = 'bandpass'; low.frequency.value = 320; low.Q.value = 1.1; g.gain.value = 0.03;
    slow.frequency.value = 0.09; deep.gain.value = 150; slow.connect(deep).connect(low.frequency);
    src.connect(low).connect(g).connect(out); src.start(); slow.start();   // a light wind
  }
  function paper(times = 1, loud = 0.2) {   // a card sliding over cloth
    if (!ac || !sound) return;
    for (let i = 0; i < times; i++) {
      const t = ac.currentTime + i * 0.13, src = ac.createBufferSource(), f = ac.createBiquadFilter(), g = ac.createGain();
      src.buffer = noise; f.type = 'bandpass'; f.Q.value = 0.9;
      f.frequency.setValueAtTime(1300, t); f.frequency.exponentialRampToValueAtTime(3800, t + 0.16);
      g.gain.setValueAtTime(0.001, t); g.gain.exponentialRampToValueAtTime(loud, t + 0.05); g.gain.exponentialRampToValueAtTime(0.0008, t + 0.22);
      src.connect(f).connect(g).connect(out); src.start(t, Math.random() * 3, 0.25);
    }
  }

  // --- the table ----------------------------------------------------------------------------------
  // a free form reading shows the cards of the latest shuffle
  const first = () => (reading && reading.spread === 'freeform' && reading.cards.length ? Math.floor((reading.cards.length - 1) / T.DECK) * T.DECK : 0);
  const places = (n) => ({ spread: !reading ? '' : T.npcsSecond(reading) ? 'worldbuilding-npcs-second' : reading.spread, trumps: reading?.trumps || 0, courts: reading?.courts || 0, n, tall: innerHeight > innerWidth });
  const save = () => { if (!T.put(reading) && reading.cards.length) tell('This reading could not be saved here.'); };
  function lay(deal) {
    const on = reading ? reading.cards.slice(first()) : [];
    go.lay(places(on.length), on, reading ? reading.turned - first() : 0, now(), deal);
    stir();
  }
  function open(r, deal) {
    reading = r; deck = null; held = -1; kind = 'guide';
    T.set('open', r.cards.length ? r.at : '');
    lay(deal); show();
  }
  function begin(spread) {
    wake();
    const r = T.deal({ spread, trumps, courts, query: $('query').value.trim(), reversals });
    open(r, true);
    if (r.cards.length) { save(); paper(r.cards.length); }
  }
  function toMenu() {
    if (reading && !reading.cards.length) reading = null;
    reading = deck = null; held = -1; T.set('open', ''); $('query').value = '';
    lay(false); show();
  }
  function hold(i) {
    if (i !== held) paper(1, 0.1);
    held = i; go.hold(i < 0 ? -1 : i - first(), now()); stir(); show();
  }
  function turn() {   // the big button
    wake();
    if (deck) return leaf(1);
    if (!reading) return;
    if (reading.spread === 'freeform') {
      T.draw(reading);
      const n = reading.cards.length - first();
      if (n === 1) go.lay(places(1), [], 0, now(), true); else go.add(places(n), now());
      T.set('open', reading.at);
    } else if (reading.turned < reading.cards.length) reading.turned++;
    else return held < 0 ? toMenu() : hold(-1);
    const i = reading.turned - 1;
    save(); paper();
    go.turn(i - first(), reading.cards[i], now());
    kind = 'guide'; hold(i);
  }
  function step(by) {
    if (deck) return leaf(by);
    if (!reading || !reading.turned) return;
    let i = held < 0 ? (by > 0 ? first() : reading.turned - 1) : held + by;
    if (i < first() || i >= reading.turned) i = -1;
    hold(i);
  }

  // the deck, leafed through card by card, by hand or on its own
  const PACES = [0, 15, 30, 60, 90];
  function openDeck() {
    wake();
    reading = null; deck = { n: 1, pace: 0, due: 0 }; held = 0; kind = 'guide'; T.set('open', '');
    go.lay({ spread: '', trumps: 0, courts: 0, n: 1, tall: false }, [], 0, now(), true);
    showCard(1);
  }
  function showCard(n) {
    deck.n = n; deck.due = performance.now() + deck.pace * 1000;
    paper(); go.turn(0, n, now()); go.hold(0, now()); stir(); show();
  }
  const leaf = (by) => { const up = T.upright(deck.n), rev = deck.n > T.DECK ? T.DECK : 0; showCard((up - 1 + by + T.DECK) % T.DECK + 1 + rev); };

  // --- words and buttons --------------------------------------------------------------------------
  function para(cls, text, lead) {
    if (!text) return;
    for (const part of text.split('\n\n')) {
      const p = document.createElement('p');
      p.className = cls;
      if (lead) { const b = document.createElement('b'); b.textContent = lead + ' '; p.append(b); lead = ''; }
      p.append(part); $('text').append(p);
    }
  }
  let written = '';
  function write() {
    const n = deck ? deck.n : reading.cards[held], key = [n, held, kind, !!deck].join();
    for (const b of $('kinds').children) b.setAttribute('aria-pressed', b.dataset.kind === kind);
    if (key === written) return;
    written = key;
    const w = T.words(n, deck ? null : reading, held), h = document.createElement('h2');
    h.textContent = w.heading; $('text').replaceChildren(h); $('text').scrollTop = 0;
    para('label', w.label);
    if (kind === 'waite') para('', w.waite, w.side + ':');
    else if (kind === 'mindful') { para('label', w.mindful[0]); para('', w.mindful[1]); }
    else { para('world', w.world); para('', w.meaning, w.side + ':'); para('dim', w.imagery); para('dim', w.position); }
  }
  function show() {
    const on = !!(reading || deck), up = !!deck || held >= 0;
    $('menu').hidden = on; $('bar').hidden = !on; $('words').hidden = !up;
    for (const s of ['note', 'find', 'past']) $(s).hidden = true;
    $('log').setAttribute('aria-expanded', false);
    names();
    if (!on) return;
    if (up) write(); else written = '';
    const free = reading && reading.spread === 'freeform', done = reading && !free && reading.turned >= reading.cards.length;
    $('turn').textContent = deck ? 'next card' : free ? `draw a card (${T.left(reading)} in the pile)` :
      !done ? `turn card ${reading.turned + 1} of ${reading.cards.length}` : up ? 'put it down' : 'a new reading';
    $('down').textContent = deck ? (deck.n > T.DECK ? 'upright' : 'reversed') : 'the table';
    $('down').disabled = !!reading && !up;
    $('write').textContent = deck ? 'find a card' : reading.journal ? 'journal *' : 'journal';
    $('write').disabled = !!reading && !reading.cards.length;
    $('leave').textContent = deck ? (deck.pace ? `every ${deck.pace}s` : 'by hand') : 'menu';
    $('prev').disabled = $('next').disabled = !!reading && !reading.turned;
    $('top').classList.toggle('deck', !!deck);
    $('log').textContent = deck ? 'menu' : 'past readings';
  }
  const tell = (text) => { $('told').textContent = text; if (text) $('past').hidden = false; };
  function sheet(id) {
    const was = $(id).hidden;
    for (const s of ['note', 'find', 'past']) $(s).hidden = true;
    $(id).hidden = !was;
    return was;
  }
  function listPast() {
    const all = T.list();
    $('readings').replaceChildren(...all.map((r) => {
      const li = document.createElement('li'), b = document.createElement('button'), t = document.createElement('b'), s = document.createElement('span');
      t.textContent = `${T.title(r)}, ${T.when(r)}`;
      s.textContent = `${r.turned} of ${r.cards.length} turned${r.query ? ': ' + r.query : ''}`;
      b.append(t, s); b.onclick = () => { wake(); open(r, true); paper(Math.min(r.cards.length, 10)); }; li.append(b);
      return li;
    }));
    if (!all.length) { const p = document.createElement('p'); p.textContent = 'No readings yet.'; $('readings').append(p); }
    $('copy').disabled = !all.length;
  }
  function findCard() {
    if (!sheet('find') || $('find').children.length) return;
    let section = '';
    for (let n = 1; n <= T.DECK; n++) {
      const c = T.card(n), b = document.createElement('button');
      if (c.section !== section) { const h = document.createElement('h3'); h.textContent = section = c.section; $('find').append(h); }
      b.textContent = c.name; b.onclick = () => showCard(n); $('find').append(b);
    }
  }

  function wire() {
    for (const b of document.querySelectorAll('[data-spread]')) b.onclick = () => begin(b.dataset.spread);
    $('browse').onclick = openDeck;
    $('reversals').onclick = () => { reversals = !reversals; $('reversals').textContent = 'reversed cards: ' + (reversals ? 'yes' : 'no'); $('reversals').setAttribute('aria-pressed', reversals); };
    $('trumps').onclick = () => { trumps = trumps % 3 + 1; $('trumps').textContent = 'starters: ' + trumps; };
    $('courts').onclick = () => { courts = courts % 3 + 1; $('courts').textContent = 'NPCs: ' + courts; };
    $('turn').onclick = turn; $('prev').onclick = () => step(-1); $('next').onclick = () => step(1);
    $('down').onclick = () => (deck ? showCard(deck.n > T.DECK ? deck.n - T.DECK : deck.n + T.DECK) : hold(-1));
    $('leave').onclick = () => {
      if (!deck) return toMenu();
      deck.pace = PACES[(PACES.indexOf(deck.pace) + 1) % PACES.length]; deck.due = performance.now() + deck.pace * 1000; show();
    };
    $('write').onclick = () => { if (deck) return findCard(); if (sheet('note')) { $('journal').value = reading.journal; $('journal').focus(); } };
    $('journal').oninput = () => { reading.journal = $('journal').value; save(); };
    $('noted').onclick = show;
    for (const b of $('kinds').children) b.onclick = () => { kind = b.dataset.kind; write(); };
    $('log').onclick = () => {
      if (deck) return toMenu();
      $('told').textContent = ''; $('carry').hidden = true;
      const on = sheet('past'); $('log').setAttribute('aria-expanded', on); if (on) listPast();
    };
    $('copy').onclick = async () => {
      try { await navigator.clipboard.writeText(T.text()); tell('Copied. Bring them in on another device, or save them as the file the terminal version uses.'); }
      catch { $('carry').hidden = false; $('carried').value = T.text(); $('carried').select(); tell('Copy the text above.'); }
    };
    $('paste').onclick = () => { $('carry').hidden = !$('carry').hidden; $('carried').value = ''; if (!$('carry').hidden) $('carried').focus(); };
    $('take').onclick = () => {
      try { const n = T.merge($('carried').value.trim()); $('carry').hidden = true; listPast(); tell(n === 1 ? 'One reading added.' : n + ' readings added.'); }
      catch { tell('That does not look like saved readings.'); }
    };
    const voice = () => { $('snd').textContent = 'sound: ' + (sound ? 'on' : 'off'); $('snd').setAttribute('aria-pressed', sound); };
    $('snd').onclick = () => { sound = !sound; T.set('sound', sound ? 'on' : 'off'); voice(); if (sound) wake(); else if (ac) ac.suspend(); };
    voice();
    $('simple').onclick = () => { T.set('view', 'simple'); location.href = 'simple.html'; };

    const cell = (e) => { const k = canvas.width / innerWidth; return [e.clientX * k / cw, e.clientY * k / ch]; };
    let from = null;
    canvas.addEventListener('pointerdown', (e) => { if (e.isPrimary && !e.button) from = [e.clientX, e.clientY]; });
    canvas.addEventListener('pointerup', (e) => {
      if (!from || !e.isPrimary) return;
      const dx = e.clientX - from[0], dy = e.clientY - from[1];
      from = null;
      if (['note', 'find', 'past'].some((s) => !$(s).hidden)) return show();
      if (!reading && !deck) return;
      if (Math.abs(dx) > 40 && Math.abs(dx) > Math.abs(dy)) return step(dx < 0 ? 1 : -1);   // a swipe
      if (deck) return leaf(e.clientX < innerWidth / 2 && beside() ? -1 : 1);
      if (held >= 0) return hold(-1);
      const i = go.at(...cell(e));
      if (i < 0) return;
      if (i + first() < reading.turned) hold(i + first()); else turn();
    });
    addEventListener('keydown', (e) => {
      if (e.ctrlKey || e.metaKey || e.altKey || /INPUT|TEXTAREA/.test(document.activeElement?.tagName)) return;
      const button = document.activeElement?.tagName === 'BUTTON';
      if (e.key === 'Escape') { if (['note', 'find', 'past'].some((s) => !$(s).hidden)) show(); else if (reading && held >= 0) hold(-1); }
      else if (!reading && !deck) return;
      else if (e.key === 'ArrowRight') step(1);
      else if (e.key === 'ArrowLeft') step(-1);
      else if ((e.key === ' ' || e.key === 'Enter') && !button && !e.repeat) { e.preventDefault(); turn(); }
    });
    let wait = 0;
    addEventListener('resize', () => { clearTimeout(wait); wait = setTimeout(() => {
      // a phone's keyboard changes the height only; leave the table alone for that
      if (/INPUT|TEXTAREA/.test(document.activeElement?.tagName) && Math.abs(canvas.width / Math.min(devicePixelRatio || 1, 3) - innerWidth) < 2) return;
      resize();
      if (reading) { lay(false); names(); if (held >= 0) go.hold(held - first(), now()); }
    }, 120); });
    document.addEventListener('visibilitychange', () => { if (ac && sound) document.hidden ? ac.suspend() : ac.resume(); });
    // the simple page, or another tab, may have moved the readings on
    addEventListener('storage', (e) => {
      if (e.key !== 'go-the-tarot:save' || !reading) return;
      const r = T.find(reading.at);
      if (r && JSON.stringify(r) !== JSON.stringify(reading)) { reading = r; held = -1; lay(false); show(); }
    });
  }

  window.tarotReady = (api) => {
    go = api;
    go.still(calm.matches);
    calm.addEventListener('change', () => go.still(calm.matches));
    painter = choosePainter();
    if (!painter) return;   // reloading without WebGL
    T.set('view', 'rich');
    wire(); lay(false); resize();
    $('load').hidden = true;
    const r = T.find(T.get('open'));
    if (r) open(r, true); else show();
    requestAnimationFrame(tick);
  };

  const failed = (e) => { console.error(e); location.replace('simple.html'); };   // the simple page needs none of this
  (async () => {
    const rt = new Go();
    const got = await fetch('scene.wasm');
    if (!got.ok) throw new Error('scene.wasm: ' + got.status);
    const { instance } = await WebAssembly.instantiate(await got.arrayBuffer(), rt.importObject);
    rt.run(instance).catch(failed);
  })().catch(failed);
})();
