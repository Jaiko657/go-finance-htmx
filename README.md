# Personal Finance Tracker

Backend for a personal finance app: Go, Chi, Postgres, Templ, htmx, with Clean Architecture, OpenTelemetry, and Docker.

## What it does

- **Login** – Email/password, bcrypt, signed session cookie; redirect to dashboard or login with error.
- **Dashboard** – Current month income/expense summary.
- **Categories** – CRUD, list by user (optional kind filter); expense and income categories.
- **Transactions** – CRUD, list with filters (date range, kind, category); soft delete.
- **API** – Same operations over JSON at `/api/v1` (categories, transactions, summary/monthly); Swagger at `/swagger`.
- **Observability** – Request ID, trace ID, structured logs (slog), Prometheus metrics at `/metrics`, optional OTLP traces.
- **Safety** – CSRF on state-changing HTML routes; API excluded. All data scoped by user.

## Architecture

- **Layered (Clean Architecture):** HTTP → Application (use cases) → Domain → Infrastructure (DB, observability).
- **Domain** – Entities (User, Category, Transaction), Kind, errors; no external dependencies.
- **Application** – TransactionService, CategoryService; depend on domain and repo interfaces only.
- **Infrastructure** – Postgres repos, db connection, auth (bcrypt, HMAC-signed cookie), observability (tracer, meter, request-scoped logger).
- **HTTP** – Chi router, middleware (RequestID, Tracing, Logger, Recoverer, RealIP, Timeout, CSRF, RequireAuth); handlers (HTMX + JSON) call services and render or write response.
- **Flow** – Request → middleware → handler → service → repo → DB; response path is handler writing JSON or Templ HTML.

## Run

```powershell
docker compose up -d
```

- App: http://localhost:8080  
- Login: http://localhost:8080/login  
- Categories: http://localhost:8080/categories · Transactions: http://localhost:8080/transactions  
- Swagger: http://localhost:8080/swagger (log in first)  
- Prometheus: http://localhost:9090 (scrapes app `/metrics`)

Seed users and sample data (optional): set `DATABASE_URL` then `go run ./cmd/seed`. Default users `api@example.com` and `demo@example.com`, password `password`.
