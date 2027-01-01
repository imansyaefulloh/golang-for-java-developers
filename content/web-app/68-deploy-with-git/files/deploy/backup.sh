#!/usr/bin/env bash
# Saves the database and the photos in ~/backups, and deletes backups older than two weeks.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
to=~/backups/$(date -u +%Y%m%d-%H%M%S)
mkdir -p "$to.part"
docker compose exec -T db pg_dump -U pigura -Fc pigura > "$to.part/database"
docker run --rm -v pigura-production_photos:/photos:ro alpine:3.25 tar -c -C /photos . > "$to.part/photos.tar"
mv "$to.part" "$to"
find ~/backups -mindepth 1 -maxdepth 1 -mtime +14 -exec rm -r {} +
echo "saved $to"
