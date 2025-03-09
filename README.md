# Personal Finance Tracker

Backend for a personal finance app: Go, Chi, Postgres, Templ, htmx, with Clean Architecture, OpenTelemetry, and Docker.

## Architecture

Layered (Clean Architecture): HTTP → Application (use cases) → Domain → Infrastructure (DB, observability). Domain has no external deps; app depends on domain interfaces; infra implements repos. See project spec in `docs/spec.md` (if present).

## Prerequisites

- Go 1.24+ (project uses 1.24 for Docker; 1.22+ may work locally with compatible deps)
- Postgres (for local run)
- Docker and Docker Compose (for full stack in containers)

Optional: [migrate](https://github.com/golang-migrate/migrate) CLI for migrations when not using Docker.

## Run with Docker (recommended)

No Make required. From the project root:

```powershell
docker compose up -d
```

Then open:

- App: http://localhost:8080
- Login: http://localhost:8080/login
- Swagger: http://localhost:8080/swagger (log in first so the session cookie is set)

Compose runs:

1. **postgres** – Postgres 16 on port 5432 (user `finance`, password `finance`, db `finance`)
2. **migrate** – Runs migrations from `./migrations` then exits
3. **app** – Builds and runs the server on port 8080

To seed a user and category after first run, use your local Go env and point at the Docker Postgres:

```powershell
$env:DATABASE_URL = "postgres://finance:finance@localhost:5432/finance?sslmode=disable"
go run ./cmd/seed
```

Then log in at http://localhost:8080/login with `api@example.com` / `password`.

Stop everything:

```powershell
docker compose down
```

## Run locally (without Docker)

1. **Postgres**  
   Create a database (e.g. `finance`) and set:

   ```powershell
   $env:DATABASE_URL = "postgres://user:password@localhost:5432/finance?sslmode=disable"
   $env:SESSION_SECRET = "any-long-random-string"
   ```

2. **Migrations**  
   Install [migrate](https://github.com/golang-migrate/migrate) and run:

   ```powershell
   migrate -path migrations -database $env:DATABASE_URL -verbose up
   ```

   Or run migrations via Docker against your local DB:

   ```powershell
   docker run --rm -v ${PWD}/migrations:/migrations migrate/migrate -path /migrations -database $env:DATABASE_URL -verbose up
   ```

3. **Build and run**

   ```powershell
   go build -o bin/server.exe ./cmd/server
   .\bin\server.exe
   ```

   Or without building:

   ```powershell
   go run ./cmd/server
   ```

4. **Seed (optional)**  
   To create a test user and category:

   ```powershell
   go run ./cmd/seed
   ```

   Then log in at http://localhost:8080/login (default `api@example.com` / `password`).

## Environment variables

| Variable | Description |
|----------|-------------|
| `DATABASE_URL` | Postgres connection string (required) |
| `SESSION_SECRET` | Secret for session signing (required) |
| `PORT` | HTTP port (default 8080) |
| `APP_ENV` | e.g. development, production (default development) |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Optional; if set, traces go to OTLP |
| `OTEL_SERVICE_NAME` | Service name for traces (default go-finance-htmx) |

Optional: `.env` in the project root (not committed); the app loads it via godotenv.

## Migrations

- **Up:** `migrate -path migrations -database "<DATABASE_URL>" -verbose up`
- **Down:** `migrate -path migrations -database "<DATABASE_URL>" -verbose down`
- **Create new:** `migrate create -path migrations -ext sql -seq -digits 6 "<name>"`

On Windows without the migrate CLI, use the migrate Docker image and mount `./migrations` as above.

## Testing

```powershell
go test ./...
```

## Observability

- **Traces:** OpenTelemetry; if `OTEL_EXPORTER_OTLP_ENDPOINT` is not set, traces go to stdout.
- **Metrics:** Prometheus format at http://localhost:8080/metrics.
- **Logs:** Structured (slog) with request_id, trace_id, user_id where available.

## API and Swagger

- **Swagger UI:** http://localhost:8080/swagger (log in first so API requests send the session cookie).
- **OpenAPI spec:** http://localhost:8080/api/openapi.yaml.
- **API base:** `/api/v1` (categories, transactions, summary/monthly). See `api/README.md` for examples and run steps.

## Make (optional)

If you have Make: `make build`, `make run`, `make seed`, `make migrate-up`, `make migrate-down`, `make docker-up`, `make docker-down`, `make test`.
