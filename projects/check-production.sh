#!/usr/bin/env bash
# Starts Pigura as on a server, with a certificate of its own, and uses it through nginx.
# It uses free ports of this computer instead of 80 and 443, and removes everything at the end.
set -euo pipefail
work=$(mktemp -d)
cp -R "$(dirname "$0")/pigura/." "$work"
cd "$work"
rm -rf certs .env
# Some of GitHub's machines have a program of their own on 127.0.0.2:443, and then nothing can
# listen on port 443 of all addresses: https://github.com/actions/runner-images/issues/15496
cat > compose.check.yaml <<'END'
services:
  nginx:
    ports: !override
      - "127.0.0.1::80"
      - "127.0.0.1::443"
END
compose() { docker compose -p pigura-check -f compose.production.yaml -f compose.check.yaml "$@"; }
trap 'compose down -v --rmi local >/dev/null 2>&1; rm -rf "$work"' EXIT
export DOMAIN=localhost DB_PASSWORD=only-for-this-check SMTP_SERVER=mail.invalid:587 EMAIL_FROM=hello@pigura.example

mkdir -p certs/live/pigura
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=localhost -addext subjectAltName=DNS:localhost \
  -keyout certs/live/pigura/privkey.pem -out certs/live/pigura/fullchain.pem 2>/dev/null
site=https://localhost
# Sends requests for the ports 80 and 443 of localhost to nginx. The addresses stay those of a server.
to_nginx() { curl -sS --connect-to "localhost:80:$http" --connect-to "localhost:443:$https" "$@"; }
visit() { to_nginx --cacert certs/live/pigura/fullchain.pem --max-time 60 -b jar -c jar "$@"; }
# expect <what> <wanted> <got>
expect() {
  [ "$2" = "$3" ] || { echo "FAIL  $1: got $3, want $2"; compose logs --tail 20; exit 1; }
  echo "ok    $1"
}
healthy() { visit -f -o /dev/null --retry 30 --retry-delay 1 --retry-all-errors "$site/health"; }
status() { visit -o answer -w '%{http_code}' "$@"; }

expect "a server publishes the ports of nginx" "80:80 443:443" "$(docker compose -f compose.production.yaml config |
  awk '$1 == "target:" { target = $2 } $1 == "published:" { gsub(/"/, "", $2); print $2 ":" target }' | xargs)"
compose up -d --build --quiet-pull
http=$(compose port nginx 80)
https=$(compose port nginx 443)
healthy
expect "http leads to https" "301 $site/galleries" "$(to_nginx -o /dev/null -w '%{http_code} %{redirect_url}' http://localhost/galleries)"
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
