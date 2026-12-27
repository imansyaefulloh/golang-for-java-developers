#!/usr/bin/env bash
# Tries the whole app with Docker: shorten, follow, restart, and stop cleanly.
# It uses its own project name and port, and removes only what it has created.
set -euo pipefail
cd "$(dirname "$0")"
export COMPOSE_PROJECT_NAME=url-shortener-check PORT=${PORT:-8099}
BASE=http://localhost:$PORT

compose() { docker compose --progress quiet "$@"; }
trap 'status=$?; [ $status = 0 ] || compose logs --tail 50; compose down --volumes; exit $status' EXIT
fail() { echo "FAIL  $1"; exit 1; }
wait_until_ready() {
  for _ in $(seq 60); do curl -fs "$BASE/healthz" >/dev/null 2>&1 && return; sleep 0.5; done
  fail "the app doesn't become ready"
}
follow() { curl -s -o /dev/null -w '%{http_code} %{redirect_url}' "$BASE/$1"; }

compose up --detach --build
wait_until_ready
echo "ok    the app and its database start"

code=$(curl -fs -d '{"url": "https://go.dev/doc"}' "$BASE/api/links" | sed -E 's/.*"code":"([^"]+)".*/\1/')
[ "$(follow "$code")" = "302 https://go.dev/doc" ] || fail "the short URL doesn't redirect"
echo "ok    a short URL redirects"

compose restart
wait_until_ready
[ "$(follow "$code")" = "302 https://go.dev/doc" ] || fail "the link is gone after a restart"
curl -fs "$BASE/api/links/$code" | grep -q '"visits":2' || fail "the visits are wrong after a restart"
echo "ok    links and visits survive a restart"

compose stop db
[ "$(curl -s -o /dev/null -w '%{http_code}' "$BASE/healthz")" = 503 ] || fail "a missing database isn't noticed"
compose start db
wait_until_ready
echo "ok    the app notices a missing database, and recovers"

# A request that is only half sent when the app has to stop.
body='{"url": "https://go.dev/ref"}'
exec 3<>"/dev/tcp/127.0.0.1/$PORT"
printf 'POST /api/links HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\nContent-Length: %d\r\n\r\n%s' ${#body} "${body:0:10}" >&3
sleep 1
start=$SECONDS
compose stop app &
sleep 2
printf '%s' "${body:10}" >&3
head -1 <&3 | grep -q 201 || fail "a running request was cut off"
wait $!
[ $((SECONDS - start)) -lt 10 ] || fail "stopping took $((SECONDS - start)) seconds"
[ "$(docker inspect -f '{{.State.ExitCode}}' "$(compose ps --all --quiet app)")" = 0 ] || fail "the app didn't end cleanly"
echo "ok    a running request is finished before the app stops"
