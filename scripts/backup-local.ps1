$ErrorActionPreference = 'Stop'
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$root = Split-Path -Parent $PSScriptRoot
$backupDir = Join-Path $root "backups/$stamp"
New-Item -ItemType Directory -Force -Path $backupDir | Out-Null
$mysqlFile = Join-Path $backupDir 'hilltalk.sql'
docker compose -f (Join-Path $root 'compose.yaml') exec -T mysql sh -c 'mysqldump -uhilltalk -p"$MYSQL_PASSWORD" --single-transaction --no-tablespaces --routines --triggers --default-character-set=utf8mb4 hilltalk > /tmp/hilltalk-backup.sql'
if ($LASTEXITCODE -ne 0) { throw 'MySQL backup failed' }
docker compose -f (Join-Path $root 'compose.yaml') cp mysql:/tmp/hilltalk-backup.sql $mysqlFile
if ($LASTEXITCODE -ne 0) { throw 'Copy MySQL backup failed' }
docker compose -f (Join-Path $root 'compose.yaml') exec -T mysql rm -f /tmp/hilltalk-backup.sql
docker compose -f (Join-Path $root 'compose.yaml') exec -T redis redis-cli -a 00000000 BGSAVE | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'Redis BGSAVE failed' }
docker run --rm -v hilltalk-local_redis_data:/source:ro -v "${backupDir}:/backup" alpine:3.23 sh -c 'cd /source && tar czf /backup/redis-data.tar.gz .'
if ($LASTEXITCODE -ne 0) { throw 'Redis volume archive failed' }
docker run --rm -v hilltalk-local_rustfs_data:/source:ro -v "${backupDir}:/backup" alpine:3.23 sh -c 'cd /source && tar czf /backup/rustfs-data.tar.gz .'
if ($LASTEXITCODE -ne 0) { throw 'RustFS volume archive failed' }
Write-Host "Backup created: $backupDir"
