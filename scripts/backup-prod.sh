#!/usr/bin/env sh
set -eu
umask 077

root_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root_dir"
test -f .env.production || { echo '.env.production is missing' >&2; exit 1; }

stamp=$(date -u +%Y%m%dT%H%M%SZ)
backup_dir=${BACKUP_DIR:-"$root_dir/backups/$stamp"}
mkdir -p "$backup_dir"
output="$backup_dir/hilltalk.sql.gz"

docker compose --env-file .env.production -f compose.prod.yaml exec -T mysql sh -c \
  'exec mysqldump -uhilltalk -p"$(cat /run/secrets/mysql_password)" --single-transaction --quick --routines --triggers --events --no-tablespaces --default-character-set=utf8mb4 hilltalk' \
  | gzip -9 > "$output"
test -s "$output"
sha256sum "$output" > "$output.sha256"

echo "MySQL backup created: $output"
echo 'Copy this backup and checksum to encrypted off-site storage, then test restoration in an isolated environment.'
