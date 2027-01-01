// "Play a while": small games for grown-ups, alone or with friends round one phone. Each game is one function in GAMES that fills the board,
// so a new one is a function and a button in site/pages/play.html. No clock, no losing, and nothing is stored or sent.
(function (root) {
  "use strict";

  // Four groups of four. In every puzzle one word looks at home in two groups, and only one way works.
  const SIXTEENS = [
    [["South Indian breakfasts", "Idli", "Dosai", "Vadai", "Pongal"], ["Chess pieces", "Knight", "Bishop", "Rook", "Pawn"], ["Planets", "Mercury", "Venus", "Mars", "Saturn"], ["Bands", "Queen", "Genesis", "Kiss", "Eagles"]],
    [["They have keys", "Piano", "Map", "Laptop", "Door"], ["They have teeth", "Comb", "Saw", "Zip", "Shark"], ["Trees", "Ash", "Pine", "Elm", "Palm"], ["Parts of a hand", "Thumb", "Knuckle", "Wrist", "Nail"]],
    [["They run", "Nose", "Tap", "River", "Engine"], ["Kinds of chair", "Rocking", "Arm", "Wheel", "Deck"], ["In a pack of cards", "Ace", "Jack", "Joker", "Spade"], ["Garden tools", "Rake", "Hoe", "Shears", "Trowel"]],
    [["A silent first letter", "Knee", "Gnome", "Wrap", "Honest"], ["Parts of the body", "Elbow", "Ankle", "Shin", "Hip"], ["Blues", "Navy", "Sky", "Royal", "Baby"], ["Dances", "Tango", "Salsa", "Waltz", "Twist"]],
    [["Coffees", "Latte", "Mocha", "Espresso", "Cortado"], ["Things you do to a photo", "Crop", "Rotate", "Blur", "Filter"], ["Money", "Rand", "Won", "Yen", "Real"], ["The true kind", "Genuine", "Actual", "Honest", "Proper"]],
    [["Cricket words", "Googly", "Wicket", "Yorker", "Over"], ["Where is it?", "Under", "Through", "Beside", "Between"], ["Dogs", "Boxer", "Poodle", "Beagle", "Pug"], ["___ ring", "Onion", "Key", "Boxing", "Wedding"]],
  ];
  // The word to get across, then the words you can't use.
  const HUSH = [
    "Umbrella: rain, wet, open, hold", "Alarm clock: wake, morning, ring, snooze", "Pizza: cheese, Italy, round, slice", "Passport: travel, country, airport, photo", "Elevator: up, down, floor, button",
    "Snow: cold, white, winter, flakes", "Wi-Fi: internet, password, phone, signal", "Yoga: stretch, mat, breathe, pose", "Honey: bee, sweet, sticky, jar", "Traffic jam: cars, road, stuck, slow",
    "Wedding: bride, marry, ring, party", "Coffee: drink, morning, beans, hot", "Library: books, quiet, read, borrow", "Cricket: bat, ball, wicket, run", "Moon: night, sky, round, space",
    "Karaoke: sing, song, microphone, words", "Sunglasses: eyes, bright, wear, dark", "Camping: tent, fire, outside, sleep", "Mango: fruit, yellow, sweet, summer", "Monday: week, work, day, Sunday",
    "Selfie: photo, phone, camera, face", "Hiccups: drink, water, breath, stop", "Jigsaw: pieces, puzzle, picture, fit", "Lighthouse: sea, ships, tower, lamp", "Recipe: cook, food, follow, kitchen",
    "Homework: school, teacher, do, evening", "Balloon: air, party, pop, float", "Nap: sleep, short, tired, afternoon", "Robot: machine, metal, computer, human", "Secret: tell, know, whisper, nobody",
    "Museum: old, paintings, visit, look", "Chess: king, board, game, black", "Volcano: hot, lava, mountain, erupt", "Ticket: pay, show, train, film", "Diet: eat, food, less, healthy", "Rainbow: colors, sky, rain, arc",
  ].map((row) => { const [word, not] = row.split(": "); return { word, not: not.split(", ") }; });
  const FRUIT = ["🍎", "🍌", "🍇", "🍊", "🥝", "🍓"], CODE = 4;

  /** How close a guess is: fruit in the right place, and right fruit in the wrong place. */
  function close(code, guess) {
    const here = code.filter((c, i) => c === guess[i]).length;
    const both = FRUIT.reduce((n, f) => n + Math.min(code.filter((c) => c === f).length, guess.filter((g) => g === f).length), 0);
    return { here, near: both - here };
  }
  /** Four picked words: "yes", "close" (three belong together) or "no". */
  function sorted(groups, picked) {
    const most = Math.max(...groups.map((g) => g.slice(1).filter((w) => picked.includes(w)).length));
    return most === 4 ? "yes" : most === 3 ? "close" : "no";
  }
  function shuffle(list, rand) {
    const out = list.slice();
    for (let i = out.length - 1; i > 0; i--) { const j = Math.floor(rand() * (i + 1)); [out[i], out[j]] = [out[j], out[i]]; }
    return out;
  }
  /** Deals everything once before anything comes again. */
  function dealer(list, rand) {
    let pile = [];
    return () => { if (!pile.length) pile = shuffle(list, rand); return pile.pop(); };
  }

  if (typeof module !== "undefined" && module.exports) { module.exports = { SIXTEENS, HUSH, FRUIT, close, sorted, dealer }; return; }

  const doc = root.document, board = doc.querySelector(".play-board"), names = [...doc.querySelectorAll("[data-play]")];
  if (!board) return;
  const rand = Math.random;
  const el = (tag, className, ...children) => { const n = doc.createElement(tag); n.className = className; n.append(...children); return n; };
  const button = (text, className, tap) => { const b = el("button", className, text); b.type = "button"; b.addEventListener("click", tap); return b; };
  const news = () => { const p = el("p", "play-news", ""); p.setAttribute("role", "status"); return p; };

  const nextSixteen = dealer(SIXTEENS, rand), nextHush = dealer(HUSH, rand);
  const GAMES = {
    clock() {
      const kinds = shuffle(["time", "time", "time", "doing", "doing", "day", "day", "time"], rand);
      let n = 0, first = 0;
      function ask() {
        const r = root.AmuseZones.round(kinds[n], rand), says = news(), there = el("strong", "", "❓");
        let missed = false;
        const place = (p, t) => el("p", "play-place", `${p.emoji} ${p.name}`, t);
        const next = button(n === kinds.length - 1 ? "Play again" : "Next", "btn", () => { if (++n < kinds.length) ask(); else GAMES.clock(); });
        next.hidden = true;
        const choices = el("div", "play-choices", ...r.options.map((o, i) => button(o, "play-pick", (e) => {
          if (i !== r.answer) { missed = true; e.target.disabled = true; says.textContent = r.tips[i]; return; }
          if (!missed) first++;
          e.target.classList.add("right");
          for (const b of choices.children) b.disabled = true;
          there.textContent = r.then;
          says.textContent = `Yes! ${r.why}${n === kinds.length - 1 ? ` That's ${first} of ${kinds.length} at the first try. 🌍` : ""}`;
          next.hidden = false;
          next.focus();
        })));
        board.replaceChildren(el("p", "muted", `${n + 1} of ${kinds.length}`), el("div", "play-places", place(r.here, el("strong", "", r.now)), place(r.there, there)), el("h2", "", r.ask), choices, says, next);
      }
      ask();
    },
    sixteen() {
      const groups = nextSixteen(), says = news(), done = el("div", "play-done"), grid = el("div", "play-grid");
      let picked = [], left = 4;
      for (const w of shuffle(groups.flatMap((g) => g.slice(1)), rand)) {
        const b = button(w, "play-pick", () => {
          if (picked.includes(b)) picked = picked.filter((x) => x !== b);
          else if (picked.length < 4) picked.push(b);
          b.setAttribute("aria-pressed", String(picked.includes(b)));
          check.disabled = picked.length !== 4;
        });
        b.setAttribute("aria-pressed", "false");
        grid.append(b);
      }
      const clear = () => { picked.forEach((b) => b.setAttribute("aria-pressed", "false")); picked = []; check.disabled = true; };
      const check = button("These four belong together", "btn", () => {
        const words = picked.map((b) => b.textContent), what = sorted(groups, words);
        if (what !== "yes") { says.textContent = what === "close" ? "So close! Three of them do. 🤏" : "Not those four. Something else is going on. 🤔"; return; }
        const g = groups.find((x) => x.includes(words[0]) && words.every((w) => x.includes(w)));
        picked.forEach((b) => b.remove());
        done.append(el("p", "", el("strong", "", g[0]), ` ${g.slice(1).join(", ")}`));
        clear();
        left--;
        says.textContent = left ? `Yes! ${left} to go.` : "All sixteen sorted! 🎉";
        if (!left) { check.hidden = true; hint.hidden = true; again.textContent = "Another sixteen"; again.focus(); }
      });
      check.disabled = true;
      const hint = button("Hint", "btn plain", () => { const g = groups.find((x) => [...grid.children].some((b) => b.textContent === x[1])); says.textContent = `One of the groups is: ${g[0]}.`; });
      const again = button("Other words", "btn plain", () => GAMES.sixteen());
      board.replaceChildren(el("p", "muted", "Sixteen words, four groups of four. One word will try to fool you."), done, grid, says, el("div", "play-row", check, hint, again));
    },
    code() {
      const code = Array.from({ length: CODE }, () => FRUIT[Math.floor(rand() * FRUIT.length)]), says = news(), tries = el("ol", "play-tries");
      let guess = [];
      const row = el("p", "play-guess", "");
      const draw = () => { row.textContent = Array.from({ length: CODE }, (_, i) => guess[i] || "⚪").join(" "); back.disabled = !guess.length; };
      const back = button("Take one back", "btn plain", () => { guess.pop(); draw(); });
      const keys = el("div", "play-row", ...FRUIT.map((f) => button(f, "play-pick fruit", () => {
        if (guess.push(f) < CODE) return draw();
        const { here, near } = close(code, guess);
        tries.append(el("li", "", `${guess.join(" ")}  ${here} in place, ${near} elsewhere`));
        guess = [];
        draw();
        if (here < CODE) { says.textContent = here + near === 0 ? "None of those at all. That's useful!" : "Noted. Try again."; return; }
        says.textContent = `Cracked in ${tries.children.length}! 🎉`;
        keys.hidden = true; back.hidden = true;
        row.textContent = code.join(" ");
        again.focus();
      })));
      const again = button("New code", "btn plain", () => GAMES.code());
      board.replaceChildren(el("p", "muted", "Four fruits are hidden in a row, and a fruit can come twice. Tap four to guess."), tries, row, keys, says, el("div", "play-row", back, again));
      draw();
    },
    hush() {
      let got = 0;
      const word = el("h2", "play-word", ""), not = el("ul", "play-not"), says = news();
      const deal = () => { const c = nextHush(); word.textContent = c.word; not.replaceChildren(...c.not.map((w) => el("li", "", w))); };
      board.replaceChildren(el("p", "muted", "Two or more people. Only you look. Describe the word without saying it, or any word below it. Hand the phone on after five."), word, not,
        el("div", "play-row", button("They got it!", "btn", () => { got++; says.textContent = `${got} so far. ${got % 5 ? "Keep going!" : "Pass the phone on! 📱"}`; deal(); }), button("Skip", "btn plain", deal)), says);
      deal();
    },
  };

  function play(name) {
    names.forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.play === name)));
    GAMES[name]();
  }
  names.forEach((b) => b.addEventListener("click", () => { play(b.dataset.play); board.scrollIntoView({ block: "nearest" }); }));
  doc.querySelector(".play").hidden = false;
  const linked = root.location.hash.slice(1); // /play/#code opens that game
  play(names.some((b) => b.dataset.play === linked) ? linked : "clock");
})(typeof window !== "undefined" ? window : undefined);
