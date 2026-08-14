#!/usr/bin/env sh
set -eu
umask 077

root_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
secret_dir="$root_dir/secrets"
mkdir -p "$secret_dir"

mysql_root=$(openssl rand -base64 36 | tr -d '\n')
mysql_password=$(openssl rand -base64 36 | tr -d '\n')
redis_password=$(openssl rand -base64 36 | tr -d '\n')
encoded_mysql=$(MYSQL_PASSWORD="$mysql_password" python3 -c 'import os,urllib.parse; print(urllib.parse.quote(os.environ["MYSQL_PASSWORD"], safe=""))')

printf '%s' "$mysql_root" > "$secret_dir/mysql_root_password"
printf '%s' "$mysql_password" > "$secret_dir/mysql_password"
printf '%s' "$redis_password" > "$secret_dir/redis_password"
printf 'hilltalk:%s@tcp(mysql:3306)/hilltalk?charset=utf8mb4&parseTime=true&loc=Asia%%2FShanghai&multiStatements=true' "$encoded_mysql" > "$secret_dir/mysql_dsn"

printf 'S3 access key: '
read -r s3_access_key
printf 'S3 secret key: '
stty -echo
read -r s3_secret_key
stty echo
printf '\n'
test -n "$s3_access_key" && test -n "$s3_secret_key"
printf '%s' "$s3_access_key" > "$secret_dir/s3_access_key"
printf '%s' "$s3_secret_key" > "$secret_dir/s3_secret_key"

chmod 600 "$secret_dir/mysql_root_password" "$secret_dir/mysql_password"
chown 100:101 "$secret_dir/mysql_dsn" "$secret_dir/redis_password" "$secret_dir/s3_access_key" "$secret_dir/s3_secret_key" 2>/dev/null || true
chmod 400 "$secret_dir/mysql_dsn" "$secret_dir/redis_password" "$secret_dir/s3_access_key" "$secret_dir/s3_secret_key"
echo "Production secrets created in $secret_dir"
