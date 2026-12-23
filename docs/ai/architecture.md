# Go Todo architecture

The application is a single Go HTTP service backed by PostgreSQL. `cmd/api/main.go` loads configuration, verifies the database connection and starts a bounded HTTP server with graceful shutdown. `GET /healthz` checks database connectivity and Swagger UI is served from `/swagger/`.

## Layers

- `internal/config` reads process environment variables and optionally a local `.env`.
- `internal/db` configures and verifies a pgx connection pool.
- `internal/todo/handler.go` registers routes, parses positive integer IDs, limits and decodes JSON and maps service errors to HTTP status codes.
- `internal/todo/service.go` validates titles and delegates persistence.
- `internal/todo/repository.go` uses parameterized SQL and maps absent rows to `ErrNotFound`. Updates apply supplied fields atomically with `UPDATE … RETURNING`.
- `internal/todo/model.go` defines JSON response and partial update shapes. `internal/docs` contains generated Swagger documentation.
- `migrations/0001_init.sql` creates the table and index. Older rows may have a null description; reads normalize it to an empty string.

## Deployment and data

The Docker image contains the Go executable and CA certificates and runs as a non-root user. Compose connects the API to PostgreSQL over its private network, publishes the API on loopback and uses a named data volume. Initialization SQL runs only on an empty database volume. Preserve existing volumes, handle schema changes additively and test on disposable databases.

The API has no authentication. Its Compose defaults are intended for local development. Keep database credentials outside Git and use suitable network security and TLS settings for remote databases.
