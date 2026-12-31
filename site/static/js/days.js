// "A day or a weekend away": two taps, a city and how long. Every plan is already in the page, so without JavaScript all of them show.
// Nothing is stored or sent.
(function (root) {
  "use strict";

  const KINDS = ["The big day", "The slow day"], WEEKEND = ["Saturday", "Sunday"];

  /** What each of a city's two days shows: { hidden, when }. `which` is the day picked when there is only one. */
  function plan(long, which) {
    return KINDS.map((kind, i) => (long === "weekend" ? { hidden: false, when: WEEKEND[i] } : { hidden: i !== which, when: kind }));
  }
  /** A city by chance, never the one on show. */
  function surprise(count, now, random) {
    if (now < 0) return Math.floor(random() * count);
    const n = Math.floor(random() * (count - 1));
    return n < now ? n : n + 1;
  }

  function start(doc) {
    const cities = [...doc.querySelectorAll(".city")], picker = doc.querySelector(".picker");
    if (!cities.length || !picker) return;
    const row = picker.querySelector(".pick-city"), other = doc.querySelector(".day-other"), note = doc.querySelector(".day-note");
    const longs = [...picker.querySelectorAll("[data-long]")];
    let city = cities.findIndex((c) => `#${c.id}` === root.location.hash), long = "day", which = 0; // a link such as /away/#rome opens Rome

    const button = (html, tap) => { const b = doc.createElement("button"); b.type = "button"; b.append(...html); b.addEventListener("click", tap); row.appendChild(b); return b; };
    const chips = cities.map((c, i) => button([...c.querySelector("h2").cloneNode(true).childNodes], () => go(i)));
    const dice = doc.createElement("span");
    dice.setAttribute("aria-hidden", "true");
    dice.textContent = "🎲";
    button([dice, " Surprise me"], () => go(surprise(cities.length, city, Math.random)));

    function draw() {
      longs.forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.long === long)));
      chips.forEach((b, i) => b.setAttribute("aria-pressed", String(i === city)));
      cities.forEach((c, i) => {
        c.hidden = i !== city;
        if (i === city) plan(long, which).forEach((d, k) => { const day = c.querySelectorAll(".day")[k]; day.hidden = d.hidden; day.querySelector(".when").textContent = d.when; });
      });
      other.hidden = city < 0 || long === "weekend";
      note.hidden = city < 0;
    }
    function go(i) {
      city = i; which = 0;
      draw();
      const h = cities[i].querySelector("h2");
      h.tabIndex = -1;
      h.focus({ preventScroll: true }); // a screen reader goes to the plan, too
      cities[i].scrollIntoView({ block: "start" });
    }
    longs.forEach((b) => b.addEventListener("click", () => { long = b.dataset.long; draw(); }));
    other.addEventListener("click", () => { which = 1 - which; draw(); cities[city].scrollIntoView({ block: "start" }); });
    picker.hidden = false;
    draw();
  }

  if (typeof module !== "undefined" && module.exports) module.exports = { plan, surprise };
  else start(root.document);
})(typeof window !== "undefined" ? window : undefined);
