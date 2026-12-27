#!/bin/bash
# Checks a running production stack from the outside.
# Usage: deploy/test-stack.sh [base URL]
#
# On the computer that runs the stack, set its Compose project name to check more:
#   STACK=golang-for-java-developers deploy/test-stack.sh
# That also stops the api for a few seconds.
#
# Uses up this address's runs, so wait five minutes before repeating it.
set -u

BASE="${1:-http://127.0.0.1:3300}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
FAILED=0

check() {
  if eval "$2"; then echo "ok    $1"; else echo "FAIL  $1 (HTTP $STATUS)"; FAILED=1; fi
}
get() { STATUS=$(curl -s -m 50 -o "$WORK/body" -D "$WORK/headers" -w '%{http_code}' "$@"); }
header() { grep -i "^$1:" "$WORK/headers" | tr -d '\r'; }
body() { cat "$WORK/body"; }
# program <Go statements>: a request with one Go program.
program() { printf '{"language":"go","files":[{"path":"main.go","content":"package main\\nimport (\\"fmt\\"; \\"time\\")\\nfunc main() { %s; time.Sleep(time.Millisecond) }"}]}' "$1"; }
run() { get -H 'Content-Type: application/json' -d "$1" "$BASE/api/runs"; }

get "$BASE/api/health"
[ "$STATUS" != 000 ] || { echo "Nothing answers at $BASE" >&2; exit 2; }
check "the api answers, and runs are on" '[ "$STATUS" = 200 ] && body | grep -q "\"runs\":\"on\""'

get "$BASE/"
check "the home page loads and is always checked for changes" '[ "$STATUS" = 200 ] && header cache-control | grep -q no-cache'
check "security headers are set" 'header content-security-policy | grep -q "default-src .self.;.*frame-ancestors .none" && header x-content-type-options | grep -q nosniff && header referrer-policy | grep -q .'
check "the server's version is hidden" '! header server | grep -q "/"'
ASSET=$(grep -o '/assets/[^"]*\.js' "$WORK/body" | head -n 1)
get "$BASE$ASSET"
check "assets are cached for a long time" '[ "$STATUS" = 200 ] && header cache-control | grep -q immutable && header x-content-type-options | grep -q nosniff'
get -H 'Accept-Encoding: gzip' "$BASE$ASSET"
check "assets are compressed" 'header content-encoding | grep -q gzip'
get "$BASE/lessons/hello-go"
check "a lesson's address opens directly" '[ "$STATUS" = 200 ] && body | grep -q "id=\"root\""'
get "$BASE/assets/missing.js"
check "a missing asset isn't answered with the page" '[ "$STATUS" = 404 ]'
get "$BASE/missing.txt"
check "a missing file isn't answered with the page" '[ "$STATUS" = 404 ]'
get "$BASE/runners/next"
check "the runners' address isn't reachable" 'body | grep -q "id=\"root\""'

run "$(program 'fmt.Println(40 + 2)')"
check "Go runs" '[ "$STATUS" = 200 ] && body | grep -q "\"stdout\":\"42"'
run '{"language":"java","files":[{"path":"Main.java","content":"class Main { public static void main(String[] a) { System.out.println(40 + 2); } }"}]}'
check "Java runs" '[ "$STATUS" = 200 ] && body | grep -q "\"stdout\":\"42"'

# The time at which each line arrives, in milliseconds.
curl -sN -m 50 -H 'Content-Type: application/json' -d "$(program 'time.Sleep(2 * time.Second); fmt.Println(1)')" "$BASE/api/runs" |
  while read -r line; do echo "$(date +%s%3N) $line"; done >"$WORK/lines"
RUNNING=$(grep -m 1 '"running"' "$WORK/lines" | cut -d' ' -f1)
RESULT=$(grep -m 1 '"result"' "$WORK/lines" | cut -d' ' -f1)
check "streamed lines aren't held back" '[ $((${RESULT:-0} - ${RUNNING:-0})) -ge 1500 ] && [ -n "$RUNNING" ]'

head -c 600000 /dev/zero | tr '\0' 'x' >"$WORK/big"
get -H 'Content-Type: application/json' --data-binary "@$WORK/big" "$BASE/api/runs"
check "an oversized request gets a JSON 413" '[ "$STATUS" = 413 ] && header content-type | grep -q problem+json && body | grep -q "\"status\":413"'

for i in $(seq 80); do
  printf 'url = "%s/api/runs"\noutput = "%s"\nheader = "Content-Type: application/json"\ndata = "{}"\nwrite-out = "%%{http_code} %%{content_type} %%header{retry-after}\\n"\nnext\n' "$BASE" "$WORK/answer$i"
done | sed '$d' >"$WORK/burst.conf"
curl -s -m 50 -K "$WORK/burst.conf" >"$WORK/burst"
check "a burst from one address is limited" 'grep -q 429 "$WORK/burst" && grep -q 400 "$WORK/burst"'
check "the limit is explained as JSON" 'grep -Eq "^429 application/problem\+json [0-9]+" "$WORK/burst" && grep -q "\"status\":429" "$WORK"/answer*'

if [ -n "${STACK:-}" ]; then
  sleep 5 # The burst is forgotten again.
  api="$(docker ps -q --filter "label=com.docker.compose.project=$STACK" --filter label=com.docker.compose.service=api)"
  web="$(docker ps -q --filter "label=com.docker.compose.project=$STACK" --filter label=com.docker.compose.service=web)"
  docker stop "$api" >/dev/null
  get "$BASE/lessons/hello-go"
  check "lessons open while the api is stopped" '[ "$STATUS" = 200 ] && body | grep -q "id=\"root\""'
  run "$(program 'fmt.Println(1)')"
  check "runs get a JSON 502 while the api is stopped" '[ "$STATUS" = 502 ] && header content-type | grep -q problem+json'
  docker restart "$web" >/dev/null
  for _ in $(seq 10); do get "$BASE/"; [ "$STATUS" = 200 ] && break; sleep 1; done
  check "the site also starts without the api" '[ "$STATUS" = 200 ]'
  docker start "$api" >/dev/null
  for _ in $(seq 20); do sleep 1; get "$BASE/api/health"; [ "$STATUS" = 200 ] && break; done
  check "the api is found again" '[ "$STATUS" = 200 ]'
  for _ in $(seq 10); do get "$BASE/api/health"; body | grep -q '"readyRunners":4' && break; sleep 1; done
  check "all runners come back within 10 seconds" 'body | grep -q "\"readyRunners\":4"'
  docker logs "$web" >"$WORK/log" 2>&1
  check "logs have shortened addresses only" 'grep -q "^[0-9.]*\.0 \[" "$WORK/log" && ! grep -E "^([0-9]{1,3}\.){3}[1-9][0-9]* \[|client: " "$WORK/log"'
fi

exit $FAILED
