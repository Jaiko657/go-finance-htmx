# API & Swagger

## Run the backend and try the API

1. Set env (e.g. in `.env` or shell):
   - `DATABASE_URL` – e.g. `postgres://localhost:5432/finance?sslmode=disable`
   - `SESSION_SECRET` – any long random string

2. Run migrations:
   ```bash
   make migrate-up
   ```
   (Requires `migrate` CLI and a running Postgres.)

3. Seed a user (optional, so you can log in and call the API):
   ```bash
   go run ./cmd/seed
   ```
   Default: email `api@example.com`, password `password`. Change in `cmd/seed/main.go` or via env if supported.

4. Start the server:
   ```bash
   go run ./cmd/server
   ```
   Server listens on `http://localhost:8080` (or `PORT`).

5. Log in in the browser:
   - Open `http://localhost:8080/login`
   - Sign in with the seeded user so the session cookie is set.

6. Open Swagger UI:
   - Open `http://localhost:8080/swagger`
   - The spec is loaded from `http://localhost:8080/api/openapi.yaml`.

7. Try the examples:
   - **Categories**: POST `/api/v1/categories` with body `{"name":"Food","kind":"expense"}` → create category. Then GET `/api/v1/categories` to list.
   - **Transactions**: POST `/api/v1/transactions` with the example body (use a real `category_id` from step above). GET `/api/v1/transactions` to list.
   - **Monthly summary**: GET `/api/v1/summary/monthly?year=2025&month=2`.

8. Check the database:
   - e.g. `psql $DATABASE_URL -c "SELECT id, email FROM users;"`
   - `SELECT * FROM categories;`
   - `SELECT id, occurred_on, amount_cents, merchant FROM transactions;`

API responses use the shape `{ "data": ..., "error": null, "meta": ... }`. Errors return `{ "data": null, "error": "message", "meta": null }` with an appropriate HTTP status (400, 404, 500).
