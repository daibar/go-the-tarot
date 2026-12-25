// The simple view, for slow or old devices: the plain version's own pages as
// text, with no Go, no canvas and nothing running between taps. Readings are
// the same ones the rich view uses; see reading.js.
(function () {
  'use strict';
  var T = window.Tarot, page = document.getElementById('page');
  var reversals = true, trumps = 1, courts = 1;

  function el(tag, text, cls) {
    var e = document.createElement(tag);
    if (text) e.appendChild(document.createTextNode(text));
    if (cls) e.className = cls;
    page.appendChild(e);
    return e;
  }
  function button(text, f, cls) { var b = el('button', text, cls); b.onclick = f; return b; }
  function clear() { page.innerHTML = ''; window.scrollTo(0, 0); }
  function space() { page.appendChild(document.createTextNode(' ')); }
  function wide(title, blurb, f) {
    var b = button(title, f, 'w'), s = document.createElement('span');
    s.appendChild(document.createTextNode(blurb)); b.appendChild(s);
  }
  function paras(text, cls) { if (text) text.split('\n\n').forEach(function (p) { el('p', p, cls); }); }

  function menu() {
    var q, past = T.list();
    T.set('open', ''); clear();
    el('h1', 'How would you like to read?');
    el('label', 'Your question, if any', 'dim').htmlFor = 'query';
    q = el('input'); q.id = 'query'; q.maxLength = 500;
    function start(spread) {
      return function () {
        var r = T.deal({ spread: spread, trumps: trumps, courts: courts, query: q.value.trim(), reversals: reversals });
        if (r.cards.length) keep(r);
        overview(r);
      };
    }
    button('reversed cards: ' + (reversals ? 'yes' : 'no'), function () { reversals = !reversals; this.textContent = 'reversed cards: ' + (reversals ? 'yes' : 'no'); });
    wide('Three card', 'mirror, oracle, talisman', start('three'));
    wide('Celtic cross', 'ten cards, the full spread', start('celtic'));
    wide('Worldbuilding', 'starters and NPCs over archetypes, conflicts, motivations, goals', start('worldbuilding'));
    button('starters: ' + trumps, function () { trumps = trumps % 3 + 1; this.textContent = 'starters: ' + trumps; }); space();
    button('NPCs: ' + courts, function () { courts = courts % 3 + 1; this.textContent = 'NPCs: ' + courts; });
    wide('Free form', 'draw as many as you like', start('freeform'));
    wide('The deck', 'all 78 cards, one by one', function () { card(null, 0, 1); });
    if (past.length) el('h1', 'Past readings');
    past.forEach(function (r) {
      wide(T.title(r) + ', ' + T.when(r), r.turned + ' of ' + r.cards.length + ' turned' + (r.query ? ': ' + r.query : ''), function () { overview(r); });
    });
  }

  function keep(r) { if (!T.put(r)) window.alert('This reading could not be saved in this browser.'); }
  function next(r) {
    if (r.spread === 'freeform') T.draw(r); else r.turned++;
    keep(r); card(r, r.turned - 1);
  }
  function more(r) {   // the button that goes on with the reading, if there is more of it
    if (r.spread === 'freeform') button('draw a card (' + T.left(r) + ' in the pile)', function () { next(r); }, 'main');
    else if (r.turned < r.cards.length) button('turn card ' + (r.turned + 1) + ' of ' + r.cards.length, function () { next(r); }, 'main');
  }

  // the worldbuilding spread as it lies on a table: starters at the top left,
  // NPCs at the far right, and the four suits under them
  function layout(r) {
    var t = el('table', '', 'lay'), ps = T.spreadOf(r).positions, across = 4, wide = 2, top, row, i, cells = {}, second = T.npcsSecond(r);
    if (r.trumps + r.courts <= 4) wide = 3;
    top = Math.ceil(Math.max(r.trumps, r.courts) / wide);
    for (i = 0; i < r.trumps; i++) cells[Math.floor(i / wide) + ',' + i % wide] = i;
    for (i = 0; i < r.courts; i++) {
      row = Math.floor(i / wide);
      cells[row + ',' + (across - Math.min(wide, r.courts - row * wide) + i % wide)] = r.trumps + (second ? 0 : 4) + i;
    }
    for (i = 0; i < 4; i++) cells[top + ',' + i] = r.trumps + (second ? r.courts : 0) + i;
    function cell(tr, at) {
      var td = tr.insertCell(-1), b, s, e;
      if (at === undefined) return;
      b = document.createElement('button'); s = document.createElement('span'); e = document.createElement('em');
      b.appendChild(document.createTextNode(T.place(ps[at])));
      s.appendChild(document.createTextNode(ps[at].deck)); b.appendChild(s);
      e.appendChild(document.createTextNode(at < r.turned ? T.card(r.cards[at]).name + (r.cards[at] > T.DECK ? ' (rev)' : '') : 'face down')); b.appendChild(e);
      b.disabled = at >= r.turned; b.onclick = function () { card(r, at); };
      td.appendChild(b);
    }
    for (row = 0; row <= top; row++) { var tr = t.insertRow(-1); for (i = 0; i < across; i++) cell(tr, cells[row + ',' + i]); }
  }

  function overview(r) {
    var j;
    T.set('open', r.cards.length ? r.at : ''); clear();
    el('h1', T.title(r));
    if (r.query) el('p', 'Your query was: ' + r.query, 'dim');
    if (r.spread === 'worldbuilding') layout(r);
    r.cards.forEach(function (n, i) {
      var w = T.words(n, r, i), at = w.label || 'Draw ' + (i + 1);
      if (i < r.turned) wide(at.replace(/^Card (\d+): /, '$1. ') + ': ' + T.heading(n), w.hook, function () { card(r, i); });
      else if (r.spread !== 'worldbuilding') el('p', at.replace(/^Card (\d+): /, '$1. ') + ': face down', 'dim');
    });
    more(r);
    if (r.cards.length) {
      el('label', 'Journal', 'dim').htmlFor = 'journal';
      j = el('textarea'); j.id = 'journal'; j.rows = 4; j.value = r.journal || '';
      j.oninput = function () { r.journal = j.value; T.put(r); };
    }
    button('menu', menu);
  }

  // one card: of a reading, or of the deck when there is no reading
  function card(r, i, n) {
    var w, lines, c;
    if (r) n = r.cards[i];
    w = T.words(n, r, i); c = T.card(n); clear();
    el('h2', w.heading); if (w.label) el('p', w.label);
    lines = c.picture.split('\n');
    if (n > T.DECK) lines.reverse();
    el('pre', lines.join('\n')).setAttribute('aria-hidden', 'true');
    paras(w.world, 'world');
    paras(w.side + ': ' + w.meaning); paras(w.imagery, 'dim'); paras(w.position, 'dim');
    if (r) {
      more(r);
      button('the whole reading', function () { overview(r); }); space();
    } else {
      button('previous', function () { card(null, 0, (n + 76) % 78 + 1); }).disabled = n > T.DECK; space();
      button('next', function () { card(null, 0, n % 78 + 1); }, '').disabled = n > T.DECK; space();
      button(n > T.DECK ? 'upright' : 'reversed', function () { card(null, 0, n > T.DECK ? n - T.DECK : n + T.DECK); }); space();
      button('menu', menu); space();
    }
    button('Waite 1911', function () { this.disabled = true; paras('Waite (1911): ' + w.waite); }); space();
    button('mindful reading', function () { this.disabled = true; el('h2', w.mindful[0]); paras(w.mindful[1]); });
  }

  T.set('view', 'simple');
  document.getElementById('rich').onclick = function () { T.set('view', 'rich'); };
  var open = T.find(T.get('open'));
  if (open) overview(open); else menu();
})();
