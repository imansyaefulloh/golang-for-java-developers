#!/usr/bin/env bash
# Replaces the database and the photos with a backup: bash deploy/restore.sh ~/backups/20261231-031700
set -euo pipefail
from=$(realpath "$1")
cd "$(dirname "$0")/.."
[ -s "$from/database" ] && [ -s "$from/photos.tar" ] || { echo "$from isn't a backup"; exit 1; }
read -rp "Replace all data with $from? Type yes: " answer
[ "$answer" = yes ] || exit 1
docker compose stop app
docker compose exec -T db pg_restore -U pigura -d pigura --clean --if-exists --single-transaction < "$from/database"
docker run --rm -i -v pigura-production_photos:/photos alpine:3.25 \
  sh -c 'find /photos -mindepth 1 -delete && tar -x -C /photos' < "$from/photos.tar"
docker compose start app
