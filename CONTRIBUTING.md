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

Each one is a single `<li>…</li>` line. Copy a line, change the words, and it joins the daily rotation.
For a riddle, keep the `<details>` part around the answer. For a fact, put a link to your source in the pull request.

## Other ways to help

- Fix a typo, an unclear sentence or a wrong fact.
- Suggest a new moment, such as "friends are over" or "rough day".
- Improve the trip planner: hand-written destinations are in `internal/plan/data/places.json`.
- Make it easier to use with a screen reader, a keyboard or a small phone.
- Report a bug: what you did, what you expected and what happened.

## House rules

- **Safe for a child to see.** It's written for grown-ups, but the kids' side is one tap away.
- **Your own words.** Don't copy text, pictures or lyrics.
- **Private.** No ads, sign-ups, tracking or third-party scripts. Don't store or send what people type.
- **No businesses named** in trip plans.

## Try it on your computer

Needs Go 1.24 or newer.

    ./tools/build.sh && python3 -m http.server -d dist 8080
    go vet ./... && go test ./...

Every pull request is built and tested automatically. By contributing, you agree to share code under the MIT
license and words under CC BY 4.0. Add yourself to [CONTRIBUTORS.md](CONTRIBUTORS.md) in the same pull request.
