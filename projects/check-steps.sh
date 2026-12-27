#!/usr/bin/env bash
# Follows the steps of the guided project like a reader: puts each step's files into
# an empty folder, and compiles and tests the result after every step. At the end,
# the folder must contain the finished app.
set -euo pipefail
cd "$(dirname "$0")"
steps=../content/project app=url-shortener
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

(cd "$work" && go mod init example.com/url-shortener 2>/dev/null)
for step in "$steps"/*/; do
  while read -r file; do
    source=$step/files/$file
    [ -e "$source" ] || source=$app/$file
    mkdir -p "$(dirname "$work/$file")"
    cp "$source" "$work/$file"
  done < <(grep -oP '^```\S+ file=\K\S+' "$step/step.md" || true)
  # The commands that change go.mod.
  while read -r command; do
    (cd "$work" && $command 2>/dev/null)
  done < <(grep -E '^go (get|mod tidy)' "$step/step.md" || true)
  unformatted=$(gofmt -l "$work")
  [ -z "$unformatted" ] || { echo "FAIL  not formatted: $unformatted"; exit 1; }
  (cd "$work" && go build -o /dev/null ./... && go vet ./... && go test ./... >/dev/null)
  echo "ok    $(basename "$step")"
done
sed -i -E 's/^go ([0-9]+\.[0-9]+)\.[0-9]+$/go \1/' "$work/go.mod" # The reader's Go version
diff --recursive --exclude=README.md --exclude=check.sh --exclude=.dockerignore "$app" "$work"
echo "ok    the result is the finished app"
