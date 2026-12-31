#!/usr/bin/env bash
# Saves the whole online database to backups/bosho-<date-time>.dump and checks the file reads back.
# Supabase runs PostgreSQL 17, and an older pg_dump refuses it: without version 17 or newer here,
# the tools come from the postgres:17-alpine Docker image.
# Run it every night, for example from cron on an always-on computer:
#   30 3 * * *  cd /path/to/restaurant-menu && make backup >> backups/backup.log 2>&1
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; . ./.env; set +a
mkdir -p backups
file="backups/bosho-$(date +%Y-%m-%d-%H%M).dump"
major=$(pg_dump --version 2>/dev/null | grep -oE '[0-9]+' | head -1 || true)
if [ "${major:-0}" -ge 17 ] && command -v pg_restore >/dev/null; then
  pg() { "$@"; }
else
  # The address (with its password) goes in through the environment, not the command line.
  pg() { docker run --rm -i --network host -e DATABASE_URL postgres:17-alpine "$@"; }
fi
# Written under another name first, so a failed backup never looks like a good one.
trap 'rm -f "$file.part"' EXIT
pg sh -c 'pg_dump --format=custom --no-owner --no-privileges "$DATABASE_URL"' > "$file.part"
pg pg_restore --list < "$file.part" > /dev/null
mv "$file.part" "$file"
echo "saved and readable: $file"
# Keep the newest 30 backups.
ls -1t backups/bosho-*.dump | tail -n +31 | while read -r old; do rm -- "$old"; done
