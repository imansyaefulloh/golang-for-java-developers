#!/usr/bin/env bash
# Renews the certificate if it ends soon. Otherwise, it does nothing.
set -euo pipefail
cd "$(dirname "$0")/.."
docker compose run --rm -T certbot renew -q --webroot -w /var/www/certbot
docker compose exec -T nginx nginx -s reload
