# Amuse

Small good things for grown-ups. No sign-up, no ads, and nothing about you is stored or sent.
The kids' version is https://kids.amuse.chat.

- `site/`: page words, layout, styles and scripts
- `cmd/site`: writes the pages to `dist/`
- `internal/plan`, `internal/planner`, `cmd/tripswasm`: the trip planner, in Go, run in the browser

## Work on it
Needs Go 1.24+.

    ./tools/build.sh && python3 -m http.server -d dist 8080
    go test ./...

Pushing to `main` tests, builds and deploys to GitHub Pages.

## Trip data
- `cities.tsv`: GeoNames, CC BY 4.0. Keep the credit on the page.
- `us_rates.csv`, `rates.csv`: GSA FY2027 rates, US only, through September 30, 2027.
- `fares.csv`: US DOT average one-way fares, 2026 Q2.
- `places.json`: 12 hand-written US destinations.

`tools/update_cities.py` and `tools/update_data.py` rebuild these. For a new fiscal year, also change
`RatesFrom` and `RatesTo` in `internal/plan/plan.go` and the dates in `internal/planner/planner.html`.

Code: MIT. Words: CC BY 4.0.
