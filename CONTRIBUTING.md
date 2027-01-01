# Contributing to Amuse

Thanks for wanting to make it better! Fixes and ideas are welcome as pull requests. Not sure where to start?
[Open an issue](https://github.com/ganapathys-ramachandran/amuse.chat/issues) and describe your idea.
For the kids' side, go to [kids.amuse.chat](https://github.com/ganapathys-ramachandran/kids.amuse.chat).

## Add a riddle, a fact or a question (no coding, 5 minutes)

You can do this on GitHub with the pencil button.

| To add | Edit |
|---|---|
| A riddle, an odd fact or a tiny challenge | `site/pages/break.html` |
| A question for two | `site/pages/two.html` |
| A city, for a day or a weekend | a new file in `site/cities/` (below) |

Each one is a single `<li>…</li>` line. Copy a line, change the words, and it joins the daily rotation.
For a riddle, keep the `<details>` part around the answer. For a fact, put a link to your source in the pull request.

## Add a city or another plan (no coding, 20 minutes)

The easy way: write it at [amuse.chat/away/add](https://amuse.chat/away/add/), then open "Share it with everyone on Amuse". It
brings you to GitHub with the file filled in. By hand:

1. Copy any file in `site/cities/`, such as `chennai.md`, and name it after your city: `mexico-city.md`.
2. Change the words. The first line is an emoji and the city, then `Country:` and `Continent:`. Then come the plans, as many
   as you like up to 12: a name for the day, and the same six lines: Morning, Lunch, Afternoon, Evening, Rain and Kids. Keep
   each line under 230 letters. To add a plan to a city that is there, write it at the end of its file.
3. Send a pull request. The page, the button and "Surprise me" pick up your city by themselves, and the checks tell you
   which line to mend if something is missing.

Write about places you know: public sights, parks, markets and museums, in an order that makes sense on foot. Food is
vegetarian. Check closing days on the official site, and put those links in the pull request.

## Add a quick game (a little JavaScript)

Each game is one function in `GAMES` in `site/static/js/quickgame.js`: a title, a board and what a tap does, with no page
code. No clock, no losing. Add how to win it to `tests/quickgame.test.js`. The same file is used on
[kids.amuse.chat](https://github.com/ganapathys-ramachandran/kids.amuse.chat), so send it there too.

## Add a game for grown-ups (a little JavaScript)

Each one is a function in `GAMES` in `site/static/js/play.js` and a button in `site/pages/play.html`. More words for "Sort the
sixteen" and "Don't say it" are rows at the top of that file. A new place for "What time is it there?" is a row in
`site/static/js/timezones.js`, which the kids' site has too.

## Other ways to help

- Fix a typo, an unclear sentence or a wrong fact.
- Suggest a new moment, such as "friends are over" or "rough day".
- Make it easier to use with a screen reader, a keyboard or a small phone.
- Report a bug: what you did, what you expected and what happened.

## House rules

- **Safe for a child to see.** It's written for grown-ups, but the kids' side is one tap away.
- **Your own words.** Don't copy text, pictures or lyrics.
- **Private.** No ads, sign-ups, tracking or third-party scripts. Don't store or send what people type.
- **No businesses named** in the day plans, except public sights, museums and markets.

## Try it on your computer

Needs Go 1.24 or newer.

    ./tools/build.sh && python3 -m http.server -d dist 8080
    go vet ./... && go test ./...

Every pull request is built and tested automatically. By contributing, you agree to share code under the
[MIT license](LICENSE) and words under [CC BY 4.0](LICENSE-CONTENT.md), so anyone may copy them with credit. Add yourself to [CONTRIBUTORS.md](CONTRIBUTORS.md) in the same pull request.
