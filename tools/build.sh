#!/usr/bin/env bash
# Builds the whole site into dist/.
set -euo pipefail
cd "$(dirname "$0")/.."
go run ./cmd/site
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o dist/grownups/away/trips.wasm ./cmd/tripswasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/js/wasm_exec.js
