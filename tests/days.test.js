// Node tests for the one-day and weekend plans (the cities themselves are checked by internal/days): node --test tests/days.test.js
"use strict";
const test = require("node:test");
const assert = require("node:assert/strict");
const { plan, surprise, groups } = require("../site/static/js/days.js");

const shown = (...args) => plan(...args).flatMap((d, i) => (d.hidden ? [] : [[i, d.when]]));

test("one day shows the chosen plan", () => {
  assert.deepEqual(shown(3, "day", 0), [[0, "Plan 1 of 3"]]);
  assert.deepEqual(shown(3, "day", 2), [[2, "Plan 3 of 3"]]);
  assert.deepEqual(shown(1, "day", 0), [[0, ""]]);
});

test("a weekend shows two in a row, and the chosen one is always there", () => {
  assert.deepEqual(shown(3, "weekend", 0), [[0, "Saturday"], [1, "Sunday"]]);
  assert.deepEqual(shown(3, "weekend", 1), [[1, "Saturday"], [2, "Sunday"]]);
  assert.deepEqual(shown(3, "weekend", 2), [[1, "Saturday"], [2, "Sunday"]]);
  assert.deepEqual(shown(1, "weekend", 0), [[0, "Saturday"]]);
});

test("cities are grouped in the order they come", () => {
  assert.deepEqual(groups(["ab", "ac", "b", "ad"], (s) => s[0]), [{ name: "a", items: ["ab", "ac", "ad"] }, { name: "b", items: ["b"] }]);
});

test("a surprise is any other city", () => {
  for (let now = 0; now < 10; now++) {
    const got = new Set(Array.from({ length: 90 }, (_, i) => surprise(10, now, () => i / 90)));
    assert.equal(got.size, 9);
    assert.ok(!got.has(now) && Math.max(...got) < 10);
  }
  assert.equal(surprise(10, -1, () => 0.99), 9);
});
