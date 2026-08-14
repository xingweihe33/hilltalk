#!/usr/bin/env sh
set -eu
root_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root_dir"

test -f .env.production || { echo 'Copy .env.production.example to .env.production and fill real values.' >&2; exit 1; }
for name in mysql_root_password mysql_password mysql_dsn redis_password s3_access_key s3_secret_key; do
  test -s "secrets/$name" || { echo "Missing secrets/$name; run scripts/init-prod-secrets.sh" >&2; exit 1; }
done

docker compose --env-file .env.production -f compose.prod.yaml config >/dev/null
docker compose --env-file .env.production -f compose.prod.yaml build --pull
docker compose --env-file .env.production -f compose.prod.yaml up -d
docker compose --env-file .env.production -f compose.prod.yaml ps
