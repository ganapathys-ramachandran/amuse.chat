# Amuse

No sign-up, no ads, and nothing about you is stored or sent.

- https://amuse.chat: front page with two doors
- https://amuse.chat/unwind/: small good things for grown-ups, each with its own short address such as `/sleep/`
- https://amuse.chat/kids/: a shortcut to the kids' side
- https://kids.amuse.chat: the kids' side, in its own repo

- `site/`: page words, layout, styles and scripts
- `site/cities/`: the day plans, one text file for each city, with its country and continent; `internal/days` reads and checks them
- `cmd/site`: writes the pages to `dist/`
- `internal/plan`, `internal/planner`, `cmd/tripswasm`: the first trip planner, in Go. The site no longer uses it: `/away/` now shows
  hand-written days, one file for each city in `site/cities/`

Want to help? See [CONTRIBUTING.md](CONTRIBUTING.md). Adding a riddle or a question needs no coding.

## Work on it
Needs Go 1.24+.

    ./tools/build.sh && python3 -m http.server -d dist 8080
    go test ./...
    node --test tests/*.test.js

Pushing to `main` scans the whole history for secrets, then tests, builds and deploys to GitHub Pages. Never commit keys,
passwords, account ids or personal details; private notes go in `*.local.md`, which git ignores.

## New Year ball drop
The card on the front page shows itself from 09:00 UTC on December 31 to 12:00 UTC on January 1, every year, and is
hidden otherwise. It is the same as on kids.amuse.chat: change `site/static/js/newyear.js` in both.

## Quick game
Whenever the ball drop is hidden, the front page shows one of five tiny games by chance. Also the same as on kids.amuse.chat:
change `site/static/js/quickgame.js` in both.

## Your own city
`/away/add/` keeps a plan in the page's own link, after the `#`, which browsers never send. It is shown as plain words, and web
addresses in it are refused. Plans for everybody come as pull requests, so a person reads each one.

## Time zones
`site/static/js/timezones.js` and its test are the same as on kids.amuse.chat (`games/site/js/timezones.js`): change both.

## Visit counter
Visits go to https://amusegrownups.goatcounter.com, separate from the kids site. To rename it, change
`site/layout.html` and `site/static/js/visits.js`. The footer total needs "Allow adding visitor counts on
your website" turned on in GoatCounter's settings.

## Trip data (first planner, not on the site)
- `cities.tsv`: GeoNames, CC BY 4.0. Keep the credit on the page.
- `us_rates.csv`, `rates.csv`: GSA FY2027 rates, US only, through September 30, 2027.
- `fares.csv`: US DOT average one-way fares, 2026 Q2.
- `places.json`: 12 hand-written US destinations.

`tools/update_cities.py` and `tools/update_data.py` rebuild these. For a new fiscal year, also change
`RatesFrom` and `RatesTo` in `internal/plan/plan.go` and the dates in `internal/planner/planner.html`.

## License: copy it, with credit
- **Code:** [MIT](LICENSE). Keep the copyright notice.
- **Words and design:** [CC BY 4.0](LICENSE-CONTENT.md). Name the author, link back, and say what you changed.
