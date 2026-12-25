// The deck, the spreads and the save, for both the rich and the simple page.
// Old-style script on purpose: the simple page is for old devices.
//
// The save is described in internal/save/save.go, which reads and writes the
// same thing for the terminal versions; change it in both or not at all.
//   go-the-tarot:save    every reading, newest first
// Kept beside it, for this browser only:
//   go-the-tarot:open    "at" of the reading on the table, or ""
//   go-the-tarot:view    "rich" or "simple": the page to open next time
//   go-the-tarot:sound   used by the rich page
(function (root) {
  'use strict';
  var DATA = root.TAROT_DATA, DECK = 78, MOST = 50, KEY = 'go-the-tarot:', memory = {};

  function get(k) {
    try { var v = root.localStorage.getItem(KEY + k); return v === null ? (memory[k] || null) : v; } catch (e) { return memory[k] || null; }
  }
  function set(k, v) {
    memory[k] = v;   // private mode: it lasts as long as the page
    try { root.localStorage.setItem(KEY + k, v); } catch (e) { return false; }
    return true;
  }

  // --- the save ---
  function whole(n, lo, hi) { return typeof n === 'number' && n % 1 === 0 && n >= lo && n <= hi; }
  function valid(r) {
    var size, i;
    if (!r || typeof r !== 'object' || typeof r.at !== 'string' || !r.at || !Array.isArray(r.cards) || !r.cards.length) return false;
    if (r.spread === 'three') size = 3;
    else if (r.spread === 'celtic') size = 10;
    else if (r.spread === 'worldbuilding') {
      if (!whole(r.trumps, 1, 3) || !whole(r.courts, 1, 3)) return false;
      size = r.trumps + r.courts + 4;
    } else if (r.spread !== 'freeform' || r.cards.length > 1000) return false;
    if (size && r.cards.length !== size) return false;
    for (i = 0; i < r.cards.length; i++) if (!whole(r.cards[i], 1, 2 * DECK)) return false;
    if (typeof (r.query || '') !== 'string' || typeof (r.journal || '') !== 'string') return false;
    return whole(r.turned, 0, r.cards.length);
  }
  function parse(text) {   // throws on anything that isn't a save this page knows
    var f = text ? JSON.parse(text) : { v: 1, readings: [] };
    if (!f || f.v !== 1 || !Array.isArray(f.readings)) throw new Error('not a Go the Tarot save, or from a newer version');
    return f;
  }
  function list() { try { return parse(get('save')).readings.filter(valid); } catch (e) { return []; } }
  function put(r) {
    var f;
    if (!valid(r)) return false;
    try { f = parse(get('save')); } catch (e) { return false; }   // never written over
    f.readings = [r].concat(f.readings.filter(function (o) { return !o || o.at !== r.at; })).slice(0, MOST);
    return set('save', JSON.stringify(f));
  }
  // takes in a save copied from somewhere else, beside what is already here
  function merge(text) {
    var here, there = parse(text), names = {};
    try { here = parse(get('save')); } catch (e) { here = { v: 1, readings: [] }; }
    there.readings = there.readings.filter(valid);
    if (!there.readings.length) throw new Error('there are no readings in that');
    there.readings.forEach(function (r) { names[r.at] = true; });
    here.readings = there.readings.concat(here.readings.filter(function (r) { return !r || !names[r.at]; }));
    here.readings.sort(function (a, b) { return String((b || {}).at) < String((a || {}).at) ? -1 : 1; });
    here.readings = here.readings.slice(0, MOST);
    set('save', JSON.stringify(here));
    return there.readings.length;
  }
  function find(at) { return list().filter(function (r) { return r.at === at; })[0] || null; }

  // --- the deck ---
  function fair(n) {   // 0..n-1 from the secure source, every value equally likely
    var a = new Uint32Array(1), limit = Math.floor(4294967296 / n) * n;
    do { (root.crypto || root.msCrypto).getRandomValues(a); } while (a[0] >= limit);
    return a[0] % n;
  }
  function shuffled(gone) {
    var out = [], n, i, j, t;
    for (n = 1; n <= DECK; n++) if (gone.indexOf(n) < 0) out.push(n);
    for (i = out.length - 1; i > 0; i--) { j = fair(i + 1); t = out[i]; out[i] = out[j]; out[j] = t; }
    return out;
  }
  function facing(n, reversals) { return reversals && fair(2) ? n + DECK : n; }
  function upright(n) { return n > DECK ? n - DECK : n; }
  // older worldbuilding readings had the NPCs dealt second, not last: a court
  // card lies where the first Pentacle now goes
  function npcsSecond(r) {
    var n = r.spread === 'worldbuilding' && r.cards.length > r.trumps ? upright(r.cards[r.trumps]) : 0;
    return n > 22 && (n - 23) % 14 >= 10;
  }
  function spreadOf(r) {
    return DATA.spreads[r.spread === 'worldbuilding' ? 'worldbuilding-' + r.trumps + '-' + r.courts + (npcsSecond(r) ? '-npcs-second' : '') : r.spread] || null;
  }
  // a new reading; a free form one starts without cards, and isn't saved until it has one
  function deal(o) {
    var r = { at: new Date().toISOString(), spread: o.spread }, pile = shuffled([]), s;
    if (o.spread === 'worldbuilding') { r.trumps = o.trumps; r.courts = o.courts; }
    r.query = o.query || ''; r.reversals = !!o.reversals; r.cards = []; r.turned = 0; r.journal = '';
    s = spreadOf(r);
    if (s) s.positions.forEach(function (p) {
      for (var i = 0; i < pile.length; i++) {
        if (p.draw && p.draw.indexOf(pile[i]) < 0) continue;
        r.cards.push(facing(pile.splice(i, 1)[0], r.reversals));
        return;
      }
    });
    return r;
  }
  function left(r) { return DECK - r.cards.length % DECK; }
  function draw(r) {   // one more card for a free form reading; every 78 are one shuffle
    var gone = r.cards.slice(r.cards.length - r.cards.length % DECK).map(upright);
    r.cards.push(facing(shuffled(gone)[0], r.reversals));
    r.turned = r.cards.length;
  }

  // --- the words ---
  function card(n) { return DATA.cards[upright(n) - 1]; }
  function heading(n, drawn) {
    var c = card(n);
    return c.name + (c.numeral ? ' - ' + c.numeral : '') + (n > DECK ? ' in shadow (reversed)' : '') + (drawn ? ' (Draw ' + drawn + ')' : '');
  }
  // what there is to say about a card, on its own (r = null) or in a reading
  function words(n, r, i) {
    var c = card(n), side = n > DECK ? 1 : 0, s = r && spreadOf(r), p = s && s.positions[i];
    return {
      heading: heading(n, r && !s ? i + 1 : 0), label: p ? p.name : '', position: p ? p.meaning : '',
      world: r && r.spread === 'worldbuilding' && c.world ? c.world[side][1] : '',
      hook: r && r.spread === 'worldbuilding' && c.world ? c.world[side][0] : c.meaning[side].split('. ')[0].replace(/\.?$/, '.'),
      side: side ? 'Reversed' : 'Upright', meaning: c.meaning[side], imagery: c.imagery, waite: c.waite[side],
      mindful: c.mindful
    };
  }
  function place(p) { return p.name.replace(/^Card \d+: | \(.*/g, ''); }   // "Adventure Starter", without its number
  function title(r) { var s = spreadOf(r); return s ? s.title : 'Free form'; }
  function when(r) {
    var d = new Date(r.at);
    return isNaN(d) ? r.at : d.toLocaleDateString(undefined, { day: 'numeric', month: 'short' }) + ' ' + d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });
  }

  root.Tarot = {
    DECK: DECK, get: get, set: set, list: list, put: put, merge: merge, find: find, valid: valid, text: function () { return get('save') || ''; },
    deal: deal, draw: draw, left: left, upright: upright, spreadOf: spreadOf, npcsSecond: npcsSecond, card: card, words: words, place: place, title: title, when: when, heading: heading
  };
})(typeof window !== 'undefined' ? window : globalThis);
