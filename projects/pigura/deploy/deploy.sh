#!/usr/bin/env bash
# Starts the version that is in this folder.
set -euo pipefail
cd "$(dirname "$0")/.."
domain=$(sed -n 's/^DOMAIN=//p' .env)

echo "== Build"
docker compose build -q
echo "== Start"
docker compose --progress quiet up -d --quiet-pull --remove-orphans
docker compose exec -T nginx sh -c '/docker-entrypoint.d/20-envsubst-on-templates.sh && nginx -t -q && nginx -s reload'

echo "== Check"
if ! curl -sS -f -o /dev/null --retry 15 --retry-delay 2 --retry-all-errors \
  --resolve "$domain:443:127.0.0.1" "https://$domain/health"; then
  docker compose logs --tail 30 app
  echo "FAILED: version $(git rev-parse --short HEAD) doesn't answer"
  exit 1
fi
docker image prune -f > /dev/null
docker builder prune -f --filter until=168h > /dev/null
echo "Version $(git rev-parse --short HEAD) runs at https://$domain"
