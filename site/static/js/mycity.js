// "Add your own city": a plan somebody writes lives in the page and, when it's done, inside its own link (after the #, which browsers
// never send to a server). Nothing is stored. What a link holds is shown as plain words only, never as HTML, and links inside it are refused.
(function (root) {
  "use strict";

  const LABELS = ["Morning", "Lunch", "Afternoon", "Evening", "Rain", "Kids"], MAX = { name: 40, title: 60, words: 230, days: 4 };
  const LINKS = /https?:|www\.|[a-z0-9-]\.(com|net|org|info|io|co|in|xyz|app|me|ru|chat)\b/i;
  const REPO = "https://github.com/ganapathys-ramachandran/amuse.chat", FOLDER = "site/cities";
  const tidy = (s) => String(s || "").replace(/\s+/g, " ").trim();

  /** The plans as text, in the same shape as the files in site/cities. */
  const dayText = (d) => [`## ${d.title}`, ...LABELS.filter((l) => d[l]).map((l) => `${l}: ${d[l]}`), ""].join("\n");
  function write(c) {
    return [`# ${c.emoji} ${c.name}`, `Country: ${c.country}`, `Continent: ${c.continent}`, "", ...c.days.map(dayText)].join("\n");
  }
  /** Text back into a city, or null if it isn't one. */
  function read(text) {
    const c = { emoji: "", name: "", country: "", continent: "", days: [] };
    for (const line of String(text).split("\n").map(tidy).filter(Boolean)) {
      const day = c.days[c.days.length - 1], [, key, words] = /^([A-Z][a-z]+): (.+)$/.exec(line) || [];
      if (line.startsWith("## ")) c.days.push({ title: line.slice(3) });
      else if (line.startsWith("# ") && !c.name) [, c.emoji, c.name] = /^# (\S{1,8}) (.+)$/.exec(line) || ["", "", ""];
      else if (!day && key === "Country") c.country = words;
      else if (!day && key === "Continent") c.continent = words;
      else if (day && LABELS.includes(key)) day[key] = words;
      else return null;
    }
    return wrong(c) ? null : c;
  }
  /** What is wrong with a plan, in words for the person writing it, or "". */
  function wrong(c) {
    if (!c.name) return "Which city is it?";
    if (!c.country) return "Which country is it in?";
    if (!c.continent) return "Which continent is it on?";
    if (!c.days.length || c.days.length > MAX.days) return `A link holds 1 to ${MAX.days} plans.`;
    const all = [c.name, c.country, c.continent];
    if (all.some((w) => w.length > MAX.name) || !/^[^\x00-\x7f]/.test(c.emoji)) return "That name is too long.";
    for (const d of c.days) {
      if (!d.title) return "Give each day a name, such as “Old streets, new lights”.";
      const lines = LABELS.map((l) => d[l]).filter(Boolean);
      if (!lines.length) return `“${d.title}” needs at least one thing to do.`;
      if (d.title.length > MAX.title || lines.some((w) => w.length > MAX.words)) return `Something in “${d.title}” is too long for a phone.`;
      all.push(d.title, ...lines);
    }
    return all.some((w) => LINKS.test(w)) ? "Please leave out web addresses." : "";
  }
  /** What a plan still needs before it can join the site for everybody. */
  function missing(c) {
    const names = { Rain: "If it rains", Kids: "With kids" };
    return c.days.map((d) => [d.title, LABELS.filter((l) => !d[l]).map((l) => names[l] || l)]).filter(([, gaps]) => gaps.length).map(([title, gaps]) => `“${title}” still needs ${gaps.join(", ")}`);
  }

  // Letters of every language, in characters that survive a chat message.
  const pack = (text) => btoa(Array.from(new TextEncoder().encode(text), (b) => String.fromCharCode(b)).join("")).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  function unpack(code) {
    try { return new TextDecoder("utf-8", { fatal: true }).decode(Uint8Array.from(atob(code.replace(/-/g, "+").replace(/_/g, "/")), (ch) => ch.charCodeAt(0))); } catch (e) { return null; }
  }
  const slug = (name) => name.normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase().replace(/[^a-z]+/g, "-").replace(/^-|-$/g, "") || "my-city";
  /** Where on GitHub it goes: a new file, already filled in if it fits in an address, or the file of a city that is there. */
  function send(c, known) {
    if (known) return { url: `${REPO}/edit/main/${FOLDER}/${known}.md`, text: c.days.map(dayText).join("\n"), how: `${c.name} is here already, so copy these lines and paste them at the end of its file.` };
    const url = `${REPO}/new/main/${FOLDER}?filename=${slug(c.name)}.md`, text = write(c), full = `${url}&value=${encodeURIComponent(text)}`;
    return full.length < 7000 ? { url: full, text, how: "The page that opens is already filled in. Press “Commit changes”, then “Propose changes”." } : { url, text, how: "Copy these lines, then paste them into the page that opens." };
  }

  function start(doc) {
    const $ = (s) => doc.querySelector(s), maker = $(".maker"), mine = $(".mine");
    if (!maker) return;
    const field = (name, within = maker) => within.querySelector(`[name="${name}"]`);
    const known = [...doc.querySelectorAll("#known option")], match = (name) => known.find((o) => o.value.toLowerCase() === tidy(name).toLowerCase());
    const days = $(".maker-days"), LINK = "#plan=";
    const el = (tag, className, text) => { const n = doc.createElement(tag); n.className = className; n.textContent = text; return n; };
    let own = false; // was it written here, or did it come in a link?

    function addDay(d = {}) {
      const box = doc.getElementById("one-day").content.firstElementChild.cloneNode(true);
      for (const input of box.querySelectorAll("input, textarea")) input.value = d[input.name] || "";
      days.append(box);
      [...days.children].forEach((b, i) => { b.querySelector("legend").textContent = `Plan ${i + 1}`; });
      $(".maker-more").hidden = days.children.length >= MAX.days;
      return box;
    }
    function fill(c) {
      for (const k of ["country", "continent", "emoji"]) field(k).value = c[k];
      if (!field("emoji").value) { field("emoji").append(el("option", "", c.emoji)); field("emoji").value = c.emoji; }
      field("city").value = c.name;
      days.replaceChildren();
      c.days.forEach(addDay);
    }
    const typed = () => ({
      emoji: field("emoji").value, name: tidy(field("city").value), country: tidy(field("country").value), continent: field("continent").value,
      days: [...days.children].map((b) => Object.fromEntries([["title", tidy(field("title", b).value)], ...LABELS.map((l) => [l, tidy(field(l, b).value)])])).filter((d, i) => i === 0 || Object.values(d).some(Boolean)),
    });
    function pickKnown() {
      const o = match(field("city").value);
      if (o) { field("country").value = o.dataset.country; field("continent").value = o.dataset.continent; if (![...field("emoji").options].some((e) => e.value === o.dataset.emoji)) field("emoji").append(el("option", "", o.dataset.emoji)); field("emoji").value = o.dataset.emoji; }
    }

    function show(c) {
      const plan = $(".mine-plan"), h = el("h2", "", `${c.emoji} ${c.name} `);
      h.append(el("small", "", `${c.country}, ${c.continent}`));
      h.tabIndex = -1;
      plan.replaceChildren(h, ...c.days.map((d) => {
        const card = el("article", "card day", ""), stops = el("ol", "stops", "");
        for (const l of LABELS.slice(0, 4)) if (d[l]) { const li = el("li", "", ""); li.append(el("strong", "", l), " ", el("span", "", d[l])); stops.append(li); }
        card.append(el("h3", "", d.title), stops);
        for (const [l, words] of [["Rain", "☔ If it rains:"], ["Kids", "🧒 With kids:"]]) if (d[l]) { const p = el("p", "tip", ""); p.append(el("strong", "", words), ` ${d[l]}`); card.append(p); }
        return card;
      }));
      $(".mine-note").hidden = own;
      $(".mine-says").textContent = own ? "Done! Your plan is in this page's address. Copy the link, or you'll lose it when you close the page." : "";
      const need = missing(c), o = match(c.name), to = send(c, o && o.dataset.id);
      $(".mine-missing").textContent = need.length ? `Before it can join the site: ${need.join("; ")}.` : "";
      $(".mine-public").hidden = need.length > 0;
      $(".mine-how").textContent = to.how;
      $(".mine-text").value = to.text;
      $(".mine-send").href = to.url;
      mine.hidden = false;
      maker.hidden = true;
      h.focus({ preventScroll: true });
      mine.scrollIntoView({ block: "start" });
    }
    function open() {
      const hash = root.location.hash, c = hash.startsWith(LINK) ? read(unpack(hash.slice(LINK.length)) || "") : null;
      if (c) { fill(c); return show(c); }
      mine.hidden = true;
      maker.hidden = false;
      if (!days.children.length) addDay();
      const o = known.find((k) => `#${k.dataset.id}` === hash); // "Add a plan" under Rome comes here as /away/add/#rome
      if (o) { field("city").value = o.value; pickKnown(); }
      if (hash.startsWith(LINK)) $(".maker-says").textContent = "That link is broken. Ask for it again, or write a new plan here.";
    }

    field("city").addEventListener("change", pickKnown);
    $(".maker-more").addEventListener("click", () => field("title", addDay()).focus());
    $(".maker-done").addEventListener("click", () => {
      const c = typed(), says = wrong(c);
      $(".maker-says").textContent = says;
      if (says) return;
      own = true;
      const to = LINK + pack(write(c));
      if (root.location.hash === to) open();
      else root.location.hash = to; // opens it, and Back goes to the form
    });
    mine.addEventListener("click", async (e) => {
      const what = e.target.dataset.do;
      if (what === "print") root.print();
      if (what === "change") { mine.hidden = true; maker.hidden = false; field("city").focus(); }
      if (what === "copy") {
        try { await root.navigator.clipboard.writeText(root.location.href); $(".mine-says").textContent = "Copied! Paste it in a message, or in your notes. 📋"; }
        catch (err) { $(".mine-says").textContent = "This browser won't let me copy. Use the address at the top of the page, or Share in the browser's menu."; }
      }
    });
    $(".mine-text").addEventListener("focus", (e) => e.target.select());
    root.addEventListener("hashchange", open);
    open();
  }

  if (typeof module !== "undefined" && module.exports) module.exports = { LABELS, write, read, wrong, missing, pack, unpack, slug, send };
  else start(root.document);
})(typeof window !== "undefined" ? window : undefined);
