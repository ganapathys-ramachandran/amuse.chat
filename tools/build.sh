#!/usr/bin/env bash
# Builds the whole site into dist/.
set -euo pipefail
cd "$(dirname "$0")/.."
go run ./cmd/site
