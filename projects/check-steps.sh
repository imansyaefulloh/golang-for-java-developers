#!/usr/bin/env bash
# Follows the guided projects like a reader: puts each step's files into an empty
# folder, runs the commands that change go.mod, and compiles and tests the result
# after every step. At the end, the folder must contain the finished app.
#
# check-steps.sh                  checks all projects
# check-steps.sh resi             checks one of url-shortener, pigura and resi
# check-steps.sh --write [name]   writes the results of pigura and resi, or of one, instead of comparing them
set -euo pipefail
cd "$(dirname "$0")"
write=
if [ "${1:-}" = --write ]; then write=yes; shift; fi
case "$write:${1:-}" in
  : | yes: | *:pigura | *:resi | :url-shortener) only=${1:-} ;;
  *) echo "usage: check-steps.sh [--write] [pigura | resi], or check-steps.sh url-shortener" >&2; exit 2 ;;
esac
[ $# -le 1 ] || { echo "check-steps.sh takes one project, or none for all" >&2; exit 2; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# Compiles and tests the folder.
check() {
  unformatted=$(gofmt -l .)
  [ -z "$unformatted" ] || { echo "FAIL  not formatted: $unformatted"; exit 1; }
  go build -o /dev/null ./... && go vet ./... && { go test ./... >"$work/log" 2>&1 || { cat "$work/log"; exit 1; }; }
}

# The reader's Go version is in go.mod, and doesn't matter here.
forget_version() { sed -i -E 's/^go ([0-9]+\.[0-9]+)\.[0-9]+$/go \1/' "$1/go.mod"; }

# follow <steps> <folder for the result> <finished app, or - if each step has all of its files>
follow() {
  mkdir "$2"
  for step in "$1"/*/; do
    for folder in $(sed -n '2,/^---$/s/^copies: *//p' "$step/step.md"); do
      [ ! -e "$2/$(basename "$folder")" ] || { echo "FAIL  $step copies $folder to a place that isn't empty"; exit 1; }
      cp -r "$folder" "$2/"
    done
    while read -r file; do
      source=$step/files/$file
      [ -e "$source" ] || [ "$3" = - ] || source=$3/$file
      mkdir -p "$(dirname "$2/$file")"
      cp "$source" "$2/$file"
    done < <(grep -oP '^```\S+ file=\K\S+' "$step/step.md" || true)
    for file in $(sed -n '2,/^---$/s/^deletes: *//p' "$step/step.md"); do rm "$2/$file"; done
    find "$2" -mindepth 1 -type d -empty -delete # Git doesn't keep empty folders either.
    while read -r command; do
      (cd "$2" && $command 2>"$work/log") || { cat "$work/log"; exit 1; }
    done < <(grep -E '^go (get|mod (init|tidy))' "$step/step.md" || true)
    (cd "$2" && check) || { echo "FAIL  $step"; exit 1; }
    echo "ok    $(basename "$step")"
  done
  forget_version "$2"
}

compare() {
  diff --recursive --exclude=README.md --exclude=check.sh --exclude=.dockerignore --exclude=uploads --exclude=.env "$1" "$2"
  echo "ok    the result is the finished app"
}

# finish <project>   compares the result with the finished app, or writes it there
finish() {
  if [ -z "$write" ]; then
    compare "$1" "$work/$1"
    return
  fi
  mkdir -p "$1"
  find "$1" -mindepth 1 -maxdepth 1 ! -name README.md ! -name uploads ! -name .env -exec rm -r {} +
  cp -r "$work/$1/." "$1/"
  echo "ok    wrote $1/"
}

wanted() { [ -z "$only" ] || [ "$only" = "$1" ]; }

if [ -z "$write" ] && wanted url-shortener; then
  follow ../content/project "$work/url-shortener" url-shortener
  finish url-shortener
fi

if wanted pigura; then
  follow ../content/web-app "$work/pigura" -
  styles=static/files/app.css # Created by pigura-styles.sh, and not a part of any chapter.
  [ -n "$write" ] || [ ! -e "pigura/$styles" ] || cp "pigura/$styles" "$work/pigura/$styles"
  finish pigura
fi

if wanted resi; then
  if [ -d ../content/testing ]; then
    follow ../content/testing "$work/resi" -
    finish resi
  else
    echo "skip  resi has no chapters yet"
  fi
fi
