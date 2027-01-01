#!/usr/bin/env bash
# Proves that the six bugs are still in the app. The tests aren't next to the code,
# because readers copy its folder. Needs TEST_DATABASE_URL.
set -euo pipefail
cd "$(dirname "$0")"
: "${TEST_DATABASE_URL:?must be the address of a PostgreSQL database for tests}"
overlay=$(mktemp)
trap 'rm -f "$overlay"' EXIT
printf '{"Replace": {"%s/shop/bugs_test.go": "%s/_bugs/bugs_test.go"}}' "$PWD" "$PWD" > "$overlay"
go vet ./...
go test -count=1 -overlay "$overlay" ./...
