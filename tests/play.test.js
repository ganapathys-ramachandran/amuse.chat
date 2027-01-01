// Node tests for "Play a while": node --test tests/play.test.js
"use strict";
const test = require("node:test");
const assert = require("node:assert/strict");
const P = require("../site/static/js/play.js");

test("sixteen: four groups of four, no word twice, short enough for a phone", () => {
  for (const groups of P.SIXTEENS) {
    const words = groups.flatMap((g) => g.slice(1));
    assert.equal(groups.length, 4);
    assert.equal(new Set(words).size, 16, String(words));
    assert.ok(words.every((w) => w.length <= 8), String(words));
  }
  const g = P.SIXTEENS[0];
  assert.equal(P.sorted(g, ["Idli", "Dosai", "Vadai", "Pongal"]), "yes");
  assert.equal(P.sorted(g, ["Knight", "Bishop", "Rook", "Queen"]), "close");
  assert.equal(P.sorted(g, ["Knight", "Bishop", "Idli", "Queen"]), "no");
});

test("don't say it: four words each, never the word itself, no card twice", () => {
  assert.equal(new Set(P.HUSH.map((c) => c.word)).size, P.HUSH.length);
  for (const { word, not } of P.HUSH) {
    assert.equal(new Set(not).size, 4, word);
    assert.ok(!not.some((w) => word.toLowerCase().split(" ").includes(w.toLowerCase())), word);
  }
});

test("the fruit code counts a fruit once, in place or elsewhere", () => {
  const [a, b, c, d, e] = P.FRUIT;
  assert.deepEqual(P.close([a, b, c, d], [a, b, c, d]), { here: 4, near: 0 });
  assert.deepEqual(P.close([a, b, c, d], [d, c, b, a]), { here: 0, near: 4 });
  assert.deepEqual(P.close([a, a, b, c], [a, e, a, a]), { here: 1, near: 1 });
  assert.deepEqual(P.close([a, b, c, d], [e, e, e, e]), { here: 0, near: 0 });
});

test("everything is dealt once before anything comes again", () => {
  const next = P.dealer([1, 2, 3, 4, 5], Math.random);
  for (let k = 0; k < 20; k++) assert.equal(new Set(Array.from({ length: 5 }, next)).size, 5);
});
