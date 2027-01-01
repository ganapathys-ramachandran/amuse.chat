// "A day or a weekend away": pick a continent, a city and a plan. Every plan is already in the page, so without JavaScript all of them show.
// Nothing is stored or sent.
(function (root) {
  "use strict";

  const WEEKEND = ["Saturday", "Sunday"];

  /** What each of a city's plans shows: { hidden, when }. A weekend is the chosen plan and the next one, or the last two. */
  function plan(count, long, which) {
    const first = long === "weekend" ? Math.max(0, Math.min(which, count - 2)) : which;
    const last = long === "weekend" ? Math.min(count - 1, first + 1) : which;
    return Array.from({ length: count }, (_, i) => ({ hidden: i < first || i > last, when: long === "weekend" ? WEEKEND[i - first] || "" : count > 1 ? `Plan ${i + 1} of ${count}` : "" }));
  }
  /** A city by chance, never the one on show. */
  function surprise(count, now, random) {
    if (now < 0) return Math.floor(random() * count);
    const n = Math.floor(random() * (count - 1));
    return n < now ? n : n + 1;
  }
  /** [{ name, items }] in the order they come. */
  function groups(list, key) {
    const out = [];
    for (const item of list) {
      const g = out.find((o) => o.name === key(item));
      if (g) g.items.push(item);
      else out.push({ name: key(item), items: [item] });
    }
    return out;
  }

  const GLOBE = { Africa: "🌍", Europe: "🌍", Asia: "🌏", Oceania: "🌏", "North America": "🌎", "South America": "🌎", Antarctica: "🐧" };

  function start(doc) {
    const cities = [...doc.querySelectorAll(".city")], picker = doc.querySelector(".picker");
    if (!cities.length || !picker) return;
    const longs = [...picker.querySelectorAll("[data-long]")], note = doc.querySelector(".day-note");
    let city = -1, continent = "", long = "day", which = 0;

    const el = (tag, className, ...children) => { const n = doc.createElement(tag); n.className = className; n.append(...children); return n; };
    const icon = (text) => { const s = el("span", "", text); s.setAttribute("aria-hidden", "true"); return s; };
    const button = (into, parts, tap) => { const b = el("button", "", ...parts); b.type = "button"; b.addEventListener("click", tap); into.append(b); return b; };

    const lands = picker.querySelector(".pick-continent"), list = picker.querySelector(".pick-city");
    const chips = [];
    const places = groups(cities.map((node, i) => ({ node, i })), (c) => c.node.dataset.continent).map(({ name, items }) => {
      const chip = button(lands, [icon(GLOBE[name] || "🌐"), ` ${name}`], () => { continent = continent === name ? "" : name; draw(); });
      const box = el("div", "countries");
      for (const country of groups(items, (c) => c.node.dataset.country)) {
        const row = el("div", "country");
        row.setAttribute("role", "group");
        row.setAttribute("aria-label", country.name);
        row.append(el("p", "country-name", country.name));
        for (const { node, i } of country.items) {
          const h = node.querySelector("h2");
          chips[i] = button(row, [h.firstElementChild.cloneNode(true), ` ${h.childNodes[1].textContent.trim()}`], () => go(i));
        }
        box.append(row);
      }
      list.append(box);
      return { name, chip, box };
    });
    button(lands, [icon("🎲"), " Surprise me"], () => go(surprise(cities.length, city, Math.random)));
    const plans = cities.map((c) => {
      const row = c.querySelector(".pick-plan"), titles = [...c.querySelectorAll(".day .title")];
      return titles.length > 1 ? titles.map((t, k) => button(row, [t.textContent], () => { which = k; draw(); })) : [];
    });

    const press = (b, on) => b.setAttribute("aria-pressed", String(on));
    function draw() {
      longs.forEach((b) => press(b, b.dataset.long === long));
      places.forEach((p) => { press(p.chip, p.name === continent); p.box.hidden = p.name !== continent; });
      chips.forEach((b, i) => press(b, i === city));
      cities.forEach((c, i) => {
        c.hidden = i !== city;
        if (i !== city) return;
        const days = [...c.querySelectorAll(".day")];
        plan(days.length, long, which).forEach((d, k) => {
          days[k].hidden = d.hidden;
          days[k].querySelector(".when").textContent = d.when;
          if (plans[i][k]) press(plans[i][k], !d.hidden);
        });
        c.querySelector(".pick-plan").hidden = !plans[i].length;
      });
      note.hidden = city < 0;
    }
    function go(i) {
      city = i; which = 0; continent = cities[i].dataset.continent;
      draw();
      const h = cities[i].querySelector("h2");
      h.tabIndex = -1;
      h.focus({ preventScroll: true }); // a screen reader goes to the plan, too
      cities[i].scrollIntoView({ block: "start" });
    }
    longs.forEach((b) => b.addEventListener("click", () => { long = b.dataset.long; draw(); }));
    picker.hidden = false;
    const linked = cities.findIndex((c) => `#${c.id}` === root.location.hash); // a link such as /away/#rome opens Rome
    if (linked < 0) draw();
    else go(linked);
  }

  if (typeof module !== "undefined" && module.exports) module.exports = { plan, surprise, groups };
  else start(root.document);
})(typeof window !== "undefined" ? window : undefined);
