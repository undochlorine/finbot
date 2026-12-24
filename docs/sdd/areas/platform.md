# Platform (current)

Human run/CI checklist is canonical in [`README.md`](../../../README.md). This file is the short agent summary.

## Env

| Variable | Required | Default | Notes |
| --- | --- | --- | --- |
| `BOT_TOKEN` | yes | — | From BotFather |
| `DATABASE_URL` | yes | — | Postgres URL. Local Compose: `postgres://finbot:finbot@127.0.0.1:5432/finbot?sslmode=disable`. Missing or non-postgres URL fails startup |
| `LOG_LEVEL` | no | `info` | `debug`, `info`, `warn`, or `error`. Invalid values fail startup |
| `TRIAL_DURATION` | no | `168h` (7 days) | Frozen on first signup as `trial_ends_at`. `0` means no trial. Negative rejected. Not enforced until `4.5` |
| `INACTIVITY_TTL` | no | `2880h` (120 days) | Inactivity window. Warn at 75%; delete after the remaining 25% if still inactive. Must be `> 0` |
| `INACTIVITY_INTERVAL` | no | `168h` (7 days) | How often the in-process inactivity job runs. Must be `> 0` |
| `ADMIN_TELEGRAM_ID` | no | unset | Numeric Telegram user id that receives `/feedback`. Empty or `0` makes `/feedback` unavailable. Negative and non-numeric fail startup |
| `DEFAULT_CURRENCY` | no | `USD` | Accepted and ignored. Empty or missing still parses as `USD`. A bank's first balance comes from `/newbank`. Later balances come from `/add` and `/set`. |
| `POSTGRES_TEST_URL` | no | Compose `finbot_test` URL in tests | Adapter integration tests. Unreachable Postgres **fails** (does not skip) |
| `REDIS_URL` | yes | — | Redis URL (`redis://` or `rediss://`, host non-empty). Local Compose: `redis://:finbot@127.0.0.1:6379/0`. Missing or invalid fails load. Unreachable Redis fails startup |
| `BOT_TTL` | no | `1h` | Sliding FSM TTL (Go duration, must be `> 0`) |
| `FX_FRESH_TTL` | no | `1h` | How long a cached USD rate table is reused (Go duration, must be `> 0`) |
| `FX_CACHE_TTL` | no | `24h` | Redis lifetime of the last good rate table (Go duration, must be `> 0` and `>= FX_FRESH_TTL`) |
| `FX_HTTP_TIMEOUT` | no | `3s` | Timeout of one exchange-rate fetch (Go duration, must be `> 0`) |
| `REDIS_TEST_URL` | no | Compose Redis URL in tests | `rediscache` integration tests. Unreachable Redis **fails** (does not skip) |
| `WEBAPP_AUTH_TTL` | no | `24h` | Max age of Mini App `initData` `auth_date`. Must be `> 0`. Do not reuse `BOT_TTL` |
| `WEBAPP_IDEMPOTENCY_TTL` | no | `24h` | How long a mutating HTTP `Idempotency-Key` is remembered. Must be `> 0` |
| `HTTP_ADDR` | no | `:8080` | Listen address for `cmd/web`. When Railway sets `PORT`, `cmd/web` binds `:$PORT` |
| `WEB_PUBLIC_URL` | no | empty | Mini App origin (`http` or `https`, host only, no path). Local Compose default: `http://127.0.0.1:8080`. Each hosted environment uses that environment's public HTTPS URL. `cmd/web` serves that origin. `cmd/bot` uses the same value for the Open app menu button and `/start` `/help` Web App button when the origin is HTTPS. The `dev` bot uses the `dev` web URL; the production bot uses the production web URL. Those origins stay distinct. |
| `ENVFILE` | no | unset | Optional dotenv path for `config.ParseConfig`. Process env wins. Production does not set this |

Copy `.env.example` to `.env` for local secrets. `.env` is gitignored. Process environment wins over `ENVFILE`.

Operator-tunable durations and limits are env vars with `envDefault` on the struct. One variable per entity: `BOT_TTL` is only the FSM. Exchange rates use `FX_FRESH_TTL`, `FX_CACHE_TTL`, and `FX_HTTP_TIMEOUT`. Inactivity uses `INACTIVITY_TTL` and `INACTIVITY_INTERVAL`. Mini App auth uses `WEBAPP_AUTH_TTL`; HTTP idempotency uses `WEBAPP_IDEMPOTENCY_TTL`. Blank or unset keeps the default. Pool sizes and statement timeouts stay code constants.

## Docker

`Dockerfile` exists (multi-stage). It builds the Mini App frontend, then `/app/bot` and `/app/web`. Image `ENTRYPOINT` stays `/app/bot`. It does not store Postgres or Redis on a local volume; pass `DATABASE_URL` and `REDIS_URL` at run time.

`cmd/web` opens Postgres, Redis, FX, and `service.New`, same as `cmd/bot`. It listens on `HTTP_ADDR` (or `:$PORT` when Railway sets `PORT`) and serves `/v1`, `/health`, and the Mini App shell at `/` (`WEB_PUBLIC_URL`). `make web` builds the Svelte app into `internal/webui/dist`, which `cmd/web` embeds. It does not long-poll Telegram. `cmd/bot` stays the only `getUpdates` consumer. Two pollers on the same token are still forbidden.

Local Compose: [`docker-compose.yml`](../../../docker-compose.yml) — `postgres:16`, `redis:7-alpine`, `bot`, and `web` (same Dockerfile, entrypoint `/app/web`, host port `8080`). Postgres/Redis healthchecks and credentials are unchanged (local/CI only). Both app services wait until Postgres and Redis are healthy, then get Compose-internal URLs (`postgres:5432`, `redis:6379`) plus `${BOT_TOKEN}` and optional vars from the project `.env`. Host ports `5432`/`6379` stay published for adapter tests and `ENVFILE=.env go run ./cmd/bot` or `./cmd/web`. `make up` is `docker compose up --build -d`. CI does **not** run Compose. Compose is not production.

## Hosting

Railway Hobby has two environments: **`dev`** and **production**. Each has a **bot** worker and a **web** service, plus Postgres and Redis. The bot stays replica **1**, sleep off, no public domain. The web service runs `/app/web`, replica **1**, sleep off, public HTTPS. Image `ENTRYPOINT` stays `/app/bot`. [`railway.toml`](../../../railway.toml) is the bot contract; [`railway.web.toml`](../../../railway.web.toml) is the web contract (start `/app/web`, health check `/health`). Railway Config as Code may be ignored for new services; set the dashboard equivalents. Hosted `DATABASE_URL` should use TLS (`sslmode=require` or the vendor URL). App uses **private** plugin URLs. `BOT_TOKEN` on web is required for Mini App `initData` checks and must match that environment's bot. `WEB_PUBLIC_URL` is that environment's HTTPS origin and is set on both the bot and web services. The `dev` bot uses the `dev` web URL; the production bot uses the production web URL. Production Mini App launch uses the production origin only. Two long-poll processes on the same bot token fight. Railway GitHub auto-deploy must stay **off**; Actions is the only deployer, and **deploy is manual** (`workflow_dispatch` + Deploy checkbox, `master`/`main` only, still `needs: common`). Distroless image has no shell — use deployment logs, not Railway Console.

Postgres is the system of record for users, banks, and operations. Rows have **no TTL**; pool `ConnMaxLifetime` / statement timeouts are connection limits, not data expiry. An in-process job (`internal/inactivity`) warns and then deletes inactive users; see [`billing.md`](billing.md). Redis FSM is expendable (`BOT_TTL`, default `1h`).

## CI

Workflow: [`.github/workflows/ci.yml`](.github/workflows/ci.yml). Runs on push to `master`/`main`, pull requests, and `workflow_dispatch`.

| Job | What |
| --- | --- |
| `unit:test` | `make test-unit` (frontend Vitest, then Go; no Postgres, no Redis). Job installs Node 22 |
| `lint` | golangci-lint (`v2.13`) with `.golangci.yaml` (includes `integration` build tags) |
| `integration:test` | `make test-integration` — `go test -p 1` over `./internal/adapter/postgres/...`, `./internal/adapter/rediscache/...`, and `./internal/adapter/httpapi/...`. Packages run one at a time because Postgres and HTTP tests share `finbot_test` and both `TRUNCATE users`. Job provides `postgres:16` (`POSTGRES_DB=finbot_test`, `POSTGRES_TEST_URL`) and `redis:7-alpine` (`REDIS_TEST_URL`) **service containers** |
| `common` | gate: succeeds only if the three jobs succeeded |
| `deploy` | `needs: common`. **Manual only:** `workflow_dispatch` with input `deploy=true` on `master`/`main`. Choose `staging` or `production`. Never on push or pull_request. Railway CLI `railway up --ci` for that environment's bot service and web service. Job-level `if` must not use `secrets`. Production uses `RAILWAY_TOKEN` / `RAILWAY_SERVICE_ID` / `RAILWAY_WEB_SERVICE_ID`. The Actions `staging` choice deploys Railway environment **`dev`** with `RAILWAY_STAGING_TOKEN` / `RAILWAY_STAGING_SERVICE_ID` / `RAILWAY_STAGING_WEB_SERVICE_ID`. Empty token or service id for the chosen environment fails the job. Use a **project token** created in that environment. Omit `RAILWAY_PROJECT_ID` / `RAILWAY_ENVIRONMENT` with a project token; passing `--environment` makes Railway reject the token. Tests still do not need `BOT_TOKEN` |

Branch protection should require `common`, not `deploy`. Human runbook: [`README.md`](../../../README.md).

## Later (step files only)

| Topic | Step |
| --- | --- |
| Rate limit / replicas / partitioning | [`4.09`](../steps/4.09-load.md) |
| Dashboards / metrics backend | [`4.17`](../steps/4.17-dashboards.md) |
| `cmd/bot`, `cmd/worker`, `cmd/web` | [`4.21`](../steps/4.21-modular-binaries.md) |
