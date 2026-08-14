# hilltalk backend

Gin API backed by MySQL 8.4, Redis 8.4, and S3-compatible object storage. The repository interfaces keep persistence separate from handlers and services; the in-memory adapter is retained only for unit tests.

## Local deployment

From `D:\hilltalk`:

```powershell
docker compose up -d --build
docker compose ps
powershell -ExecutionPolicy Bypass -File .\scripts\smoke-local.ps1
```

Local endpoints:

- API: `http://127.0.0.1:8080/api/v1`
- API health: `http://127.0.0.1:8080/healthz`
- MySQL: `127.0.0.1:3306`, database/user `hilltalk`
- Redis: `127.0.0.1:6379`
- RustFS S3 API: `http://127.0.0.1:9000`
- RustFS console: `http://127.0.0.1:9001`

All local service passwords are `00000000`; the S3 access key is `hilltalk`. These credentials are for loopback-only development and must never be reused on a server.

Stop services without deleting data:

```powershell
docker compose down
```

Run migrations manually:

```powershell
cd backend
go run ./cmd/migrate
```

Migrations also run automatically before the API starts. Applied filenames and SHA-256 checksums are stored in `schema_migrations`; changing an applied migration is rejected. Add a new numbered migration instead.

## Verification and backup

```powershell
cd backend
go test ./...
go vet ./...
go test -tags=integration ./integration

cd ..
powershell -ExecutionPolicy Bypass -File .\scripts\backup-local.ps1
```

Backups are written under the ignored `backups/` directory and contain a MySQL logical dump plus Redis and RustFS volume archives.

## Storage behavior

- MySQL is the durable source for users, privacy, posts, likes, comments, review objects, reviews, nominations, news, and ranking statistics.
- Redis stores SHA-256-keyed sessions, shared rate limits, rankings/news caches, and hot like state.
- Writes commit to MySQL before cache updates. This local deployment favors durability over asynchronous counter write-back.
- RustFS stores uploaded objects. MySQL stores only object URLs/keys.
- Review and nomination submissions enter `pending` status.

## Main configuration

- `HILLTALK_MYSQL_DSN`
- `HILLTALK_MYSQL_MAX_OPEN_CONNS`, `HILLTALK_MYSQL_MAX_IDLE_CONNS`
- `HILLTALK_REDIS_ADDR`, `HILLTALK_REDIS_PASSWORD`, `HILLTALK_REDIS_DB`
- `HILLTALK_S3_ENDPOINT`, `HILLTALK_S3_PUBLIC_ENDPOINT`, `HILLTALK_S3_REGION`
- `HILLTALK_S3_BUCKET`, `HILLTALK_S3_ACCESS_KEY`, `HILLTALK_S3_SECRET_KEY`
- `HILLTALK_MIGRATIONS_DIR`
- `HILLTALK_ALLOWED_ORIGINS`, `HILLTALK_SESSION_TTL`, `HILLTALK_RATE_LIMIT_PER_MIN`

Before server deployment, replace every local credential, enable TLS, restrict trusted proxies and network exposure, move secrets into a secret manager, configure automated backups, and choose a supported production S3 provider.
