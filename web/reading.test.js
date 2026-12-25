// node --test web/   (after make web, which writes dist/data.js)
'use strict';
const test = require('node:test'), assert = require('node:assert'), fs = require('node:fs'), path = require('node:path');
const box = {};
globalThis.localStorage = { getItem: (k) => (k in box ? box[k] : null), setItem: (k, v) => { box[k] = String(v); } };
(0, eval)(fs.readFileSync(path.join(__dirname, '../dist/data.js'), 'utf8'));
(0, eval)(fs.readFileSync(path.join(__dirname, 'reading.js'), 'utf8'));
const T = globalThis.Tarot, KEY = 'go-the-tarot:save';
const fixture = fs.readFileSync(path.join(__dirname, '../internal/save/testdata/save.json'), 'utf8');

test('reads the save the Go side reads, and keeps what it does not know', () => {
  box[KEY] = fixture;
  assert.equal(T.list().map((r) => r.spread).join(' '), 'celtic worldbuilding three freeform');
  const r = T.list()[2];
  r.turned = 2;
  assert.ok(T.put(r));
  assert.match(box[KEY], /"extra":\{"kept":true\}/);
  assert.equal(T.list()[0].at, r.at);
  assert.equal(T.list().length, 4);
});

test('never writes over a save it cannot read', () => {
  for (const bad of ['{', '[]', '{"v":2,"readings":[]}', '{"readings":[]}']) {
    box[KEY] = bad;
    assert.equal(T.put(T.deal({ spread: 'three' })), false);
    assert.equal(box[KEY], bad);
  }
});

test('takes in a copied save without losing or doubling readings', () => {
  box[KEY] = '';
  T.put(T.deal({ spread: 'three' }));
  assert.equal(T.merge(fixture), 4);
  assert.equal(T.merge(fixture), 4);
  assert.equal(T.list().length, 5);
  assert.throws(() => T.merge('{"v":1,"readings":[]}'));
  assert.throws(() => T.merge('hello'));
});

test('deals fair, whole spreads', () => {
  for (let k = 0; k < 300; k++) {
    const o = [{ spread: 'three' }, { spread: 'celtic', reversals: true }, { spread: 'worldbuilding', trumps: 3, courts: 3, reversals: true }][k % 3];
    const r = T.deal(o), up = r.cards.map(T.upright);
    assert.ok(T.valid(r), JSON.stringify(r));
    assert.equal(new Set(up).size, up.length);
    if (!o.reversals) assert.ok(r.cards.every((c) => c <= 78));
    T.spreadOf(r).positions.forEach((p, i) => { if (p.draw) assert.ok(p.draw.includes(up[i])); });
  }
});

test('deals the NPCs last, and opens older readings that had them second', () => {
  const decks = (r) => T.spreadOf(r).positions.map((p) => p.deck).join();
  const r = T.deal({ spread: 'worldbuilding', trumps: 2, courts: 1, reversals: true });
  assert.equal(decks(r), 'Major Arcana,Major Arcana,Pentacles,Swords,Cups,Wands,Court Cards');
  box[KEY] = fixture;
  assert.equal(decks(T.list()[1]), decks({ spread: 'worldbuilding', trumps: 2, courts: 1, cards: [2, 99, 33] }));
  const old = { ...r, cards: [2, 99, 142, 37, 129, 23, 65] };
  assert.equal(decks(old), 'Major Arcana,Major Arcana,Court Cards,Pentacles,Swords,Cups,Wands');
  T.spreadOf(old).positions.forEach((p, i) => assert.ok(p.draw.includes(T.upright(old.cards[i]))));
});

test('free form goes through the whole deck before a card comes back', () => {
  const r = T.deal({ spread: 'freeform', reversals: true });
  for (let i = 0; i < 156; i++) T.draw(r);
  assert.equal(new Set(r.cards.slice(0, 78).map(T.upright)).size, 78);
  assert.equal(new Set(r.cards.slice(78).map(T.upright)).size, 78);
  assert.ok(T.valid(r));
});

test('has words for every card, both ways up', () => {
  for (let n = 1; n <= 156; n++) {
    const w = T.words(n, null, 0);
    for (const k of ['heading', 'meaning', 'imagery', 'waite']) assert.ok(w[k], n + ' ' + k);
    assert.ok(w.mindful[0] && w.mindful[1], n + ' mindful');
  }
});
