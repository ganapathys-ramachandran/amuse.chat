// Node tests for "Add your own city": node --test tests/mycity.test.js
"use strict";
const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const M = require("../site/static/js/mycity.js");

const FILE = fs.readFileSync(path.join(__dirname, "../internal/days/testdata/made-on-the-page.md"), "utf8");
const madurai = () => M.read(FILE);

test("it writes the very file the builder reads, in any letters, and a link brings it all back", () => {
  const c = madurai();
  assert.equal(c.days.length, 2);
  assert.equal(M.write(c), FILE);
  const code = M.pack(FILE);
  assert.match(code, /^[\w-]+$/, "a chat app won't break it");
  assert.equal(M.unpack(code), FILE);
});

test("the lines and lengths are the builder's", () => {
  const go = fs.readFileSync(path.join(__dirname, "../internal/days/days.go"), "utf8");
  assert.deepEqual(M.LABELS, JSON.parse(`[${/var Labels = \[\]string\{(.*)\}/.exec(go)[1]}]`));
  const c = madurai();
  const most = Number(/const MaxWords = (\d+)/.exec(go)[1]);
  c.days[0].Lunch = "a".repeat(most);
  assert.equal(M.wrong(c), "");
  c.days[0].Lunch += "a";
  assert.match(M.wrong(c), /too long/);
});

test("a broken or naughty link opens nothing", () => {
  for (const code of ["", "!!!", "abc", M.pack("hello"), M.pack(FILE + "\nsomething else"), M.pack(FILE.replace("Parotta.", "Go to evil.com now")), M.pack(FILE.replace("Parotta.", "https://x.y")), M.pack(FILE.replace("Madurai", "M".repeat(41)))]) {
    assert.equal(M.read(M.unpack(code) || ""), null, code);
  }
});

test("a day can be short for a friend, but must be whole for everybody", () => {
  const c = madurai();
  assert.deepEqual(M.missing(c), []);
  c.days[1] = { title: "Lazy", Morning: "Sleep." };
  assert.equal(M.wrong(c), "");
  assert.deepEqual(M.missing(c), ["“Lazy” still needs Lunch, Afternoon, Evening, If it rains, With kids"]);
  assert.deepEqual(M.read(M.write(c)).days[1], c.days[1]);
  c.days[1] = { title: "Empty" };
  assert.match(M.wrong(c), /at least one thing/);
});

test("GitHub gets a new file, or the end of one that is there", () => {
  const fresh = M.send(madurai());
  const url = new URL(fresh.url);
  assert.equal(url.pathname, "/ganapathys-ramachandran/amuse.chat/new/main/site/cities");
  assert.equal(url.searchParams.get("filename"), "madurai.md");
  assert.equal(url.searchParams.get("value"), FILE);
  const more = M.send(madurai(), "madurai");
  assert.match(more.url, /\/edit\/main\/site\/cities\/madurai\.md$/);
  assert.ok(more.text.startsWith("## Flowers"));
  assert.equal(M.slug("São Paulo"), "sao-paulo");
  assert.equal(M.slug("மதுரை"), "my-city");
});
