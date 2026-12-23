# Go Todo

A layered JSON REST API using Go 1.27.5, PostgreSQL 19, pgx v5 and Swagger UI.

The HTTP handler translates JSON requests into service calls. The service enforces title rules and the repository owns PostgreSQL queries. The database stores timestamps and nullable legacy descriptions. Partial updates use one SQL statement so independent field updates do not overwrite one another. [Architecture](docs/ai/architecture.md)

## Quick start with Docker

Requires Docker with Compose. The API is published on loopback only, has no authentication, and is intended for local development.

```sh
docker compose up --build --wait
```

- API: http://localhost:18082/todos
- Swagger UI: http://localhost:18082/swagger/index.html
- Database readiness: http://localhost:18082/healthz

To change the host port or development database password, set `TODO_HOST_PORT` or `TODO_POSTGRES_PASSWORD` in the environment or in a local `.env` (see `.env.example`). Compose uses a fixed local development database password if `TODO_POSTGRES_PASSWORD` is unset. For existing `.env` files, preserve the original values by copying the file to `.env.backup` before editing (both files are Git-ignored); add the optional Compose settings without changing the native DSN. PostgreSQL is internal to the Compose network. The initial schema is applied on the first start of the named volume. For an existing database, apply `migrations/0001_init.sql` using `psql`. `docker compose down` stops the services and preserves the named volume.

## Run locally

Install Go 1.27.5 or a newer compatible patch and PostgreSQL. Create a development database and apply the schema:

```sh
psql "$TODO_DB_DSN" -f migrations/0001_init.sql
go run ./cmd/api
```

Set `TODO_DB_DSN` before starting the application, e.g. `postgres://todo:replace-me@localhost:5432/todo?sslmode=disable`. `TODO_HTTP_ADDR` defaults to `:8080`. The API also reads a local `.env`; process environment variables take precedence. Use an appropriate TLS configuration and real secrets for remote databases. Never commit secrets. If you used a real credential from the old tracked `.env`, rotate it because Git history may contain it.

## API

| Method | Path | Success |
| --- | --- | --- |
| GET | `/todos` | 200, ordered JSON array |
| POST | `/todos` | 201, created todo |
| GET | `/todos/{id}` | 200, todo |
| PUT | `/todos/{id}` | 200, updated todo |
| DELETE | `/todos/{id}` | 204, including already deleted IDs |

`POST` accepts `{"title":"Read a book","description":"Chapter 1"}`. `PUT` accepts any combination of `title`, `description` and `isDone`; omitted or null fields remain unchanged, an empty description clears it, and a blank title is rejected. Request IDs must be positive PostgreSQL integer IDs. JSON requests are limited to 1 MiB. Validation errors return 400 (or 413 for an oversized body), missing rows on GET/PUT return 404, and database errors return 500 with a generic message.

### Try the API

```sh
curl -fsS -X POST http://localhost:18082/todos \
  -H 'Content-Type: application/json' -d '{"title":"Read a book","description":"Chapter 1"}'
curl -fsS http://localhost:18082/todos
# Replace 1 with the ID from the creation response.
curl -fsS -X PUT http://localhost:18082/todos/1 \
  -H 'Content-Type: application/json' -d '{"isDone":true,"description":""}'
```

If readiness fails, inspect `docker compose logs api db` and confirm that the database is initialized. If the host port is occupied, change `TODO_HOST_PORT`. The application assumes trusted local callers. Keep it on loopback unless you add an authenticated deployment boundary.

## Development and verification

See [development instructions](AGENTS.md), [architecture](docs/ai/architecture.md) and the [development workflow](docs/ai/workflow.md).

```sh
go mod tidy
go generate ./...
go vet ./...
go test -race ./...
go mod verify
go tool govulncheck ./...
```

`go generate` updates the checked-in Swagger specification. For the real PostgreSQL CRUD and concurrency test, set `TODO_TEST_DB_DSN` to a disposable database whose user can create schemas, then repeat the test command. The integration test creates and removes its own uniquely named schema. With no test DSN it is skipped automatically. GitHub Actions runs it with PostgreSQL 19.

Service unit tests cover the validation boundary and partial-update semantics independently of the database. Handler tests exercise the HTTP contract. See the [development workflow](docs/ai/workflow.md), [repository rules](AGENTS.md) and [CI runs](../../actions).

Optional local Git safeguards require Go and Git on PATH:

```sh
git config core.hooksPath .githooks
```
