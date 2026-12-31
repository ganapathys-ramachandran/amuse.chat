// Node tests for the one-day and weekend plans (the cities themselves are checked by internal/days): node --test tests/days.test.js
"use strict";
const test = require("node:test");
const assert = require("node:assert/strict");
const { plan, surprise } = require("../site/static/js/days.js");

test("one day shows one, a weekend shows both", () => {
  assert.deepEqual(plan("day", 0), [{ hidden: false, when: "The big day" }, { hidden: true, when: "The slow day" }]);
  assert.deepEqual(plan("day", 1).map((d) => d.hidden), [true, false]);
  assert.deepEqual(plan("weekend", 1), [{ hidden: false, when: "Saturday" }, { hidden: false, when: "Sunday" }]);
});

test("a surprise is any other city", () => {
  for (let now = 0; now < 10; now++) {
    const got = new Set(Array.from({ length: 90 }, (_, i) => surprise(10, now, () => i / 90)));
    assert.equal(got.size, 9);
    assert.ok(!got.has(now) && Math.max(...got) < 10);
  }
  assert.equal(surprise(10, -1, () => 0.99), 9);
});
