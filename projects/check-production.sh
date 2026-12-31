#!/usr/bin/env bash
# Starts Pigura as on a server, with a certificate of its own, and uses it through nginx.
# It needs the ports 80 and 443, and removes everything at the end.
set -euo pipefail
work=$(mktemp -d)
cp -R "$(dirname "$0")/pigura/." "$work"
cd "$work"
rm -rf certs .env
compose() { docker compose -p pigura-check -f compose.production.yaml "$@"; }
trap 'compose down -v --rmi local >/dev/null 2>&1; rm -rf "$work"' EXIT
export DOMAIN=localhost DB_PASSWORD=only-for-this-check SMTP_SERVER=mail.invalid:587 EMAIL_FROM=hello@pigura.example

mkdir -p certs/live/pigura
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=localhost -addext subjectAltName=DNS:localhost \
  -keyout certs/live/pigura/privkey.pem -out certs/live/pigura/fullchain.pem 2>/dev/null
site=https://localhost
visit() { curl -sS --cacert certs/live/pigura/fullchain.pem --max-time 60 -b jar -c jar "$@"; }
# expect <what> <wanted> <got>
expect() {
  [ "$2" = "$3" ] || { echo "FAIL  $1: got $3, want $2"; compose logs --tail 20; exit 1; }
  echo "ok    $1"
}
healthy() { visit -f -o /dev/null --retry 30 --retry-delay 1 --retry-all-errors "$site/health"; }
status() { visit -o answer -w '%{http_code}' "$@"; }

compose up -d --build --quiet-pull
healthy
expect "http leads to https" "301 $site/galleries" "$(curl -sS -o /dev/null -w '%{http_code} %{redirect_url}' http://localhost/galleries)"
styles=$(visit "$site/" | grep -oE '/static/app\.css\?v=[0-9a-f]+')
expect "the styles arrive" 200 "$(status "$site$styles")"
expect "sign up" 303 "$(status -H "Origin: $site" -d 'email=dewi@mail.example&password=correct horse' "$site/sign-up")"
expect "create a gallery" 303 "$(status -H "Origin: $site" -d title=Sea "$site/galleries")"
expect "a form from another site" 403 "$(status -H 'Origin: https://evil.example' -d title=Bad "$site/galleries")"
{ printf 'GIF89a'; head -c 15000000 /dev/zero; } > photo.gif
expect "upload 15 MB" 303 "$(status -F photos=@photo.gif "$site/galleries/1/photos")"
expect "upload 105 MB" 413 "$(status -F photos=@photo.gif -F photos=@photo.gif -F photos=@photo.gif -F photos=@photo.gif \
  -F photos=@photo.gif -F photos=@photo.gif -F photos=@photo.gif "$site/galleries/1/photos")"
expect "the app explains the limit" 1 "$(grep -c 'Upload at most 100 MB at once' answer)"

compose up -d --force-recreate --no-deps app
healthy
expect "the photo is still there after a new container" 1 "$(visit "$site/galleries/1" | grep -c '<img')"
