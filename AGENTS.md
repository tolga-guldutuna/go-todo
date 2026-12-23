# Go Todo development instructions

Read [architecture](docs/ai/architecture.md) and [development workflow](docs/ai/workflow.md) before cross-layer changes.

- Keep handlers responsible for HTTP, services for validation and repositories for SQL. Preserve routes and response fields unless a contract change is requested.
- Keep SQL parameterized and partial updates atomic. Preserve compatibility with nullable legacy descriptions and idempotent deletion.
- Do not expose database errors or credentials. Keep `.env` local and commit only `.env.example` with placeholders.
- Keep Go and modules on verified stable versions. Run `go mod tidy` after dependency changes.
- Run `go generate ./...` after Swagger annotations change and commit all generated documentation.
- Verify `gofmt -l .`, `go vet ./...`, `go test -race ./...`, `go mod verify`, and `go tool govulncheck ./...`. For persistence changes, set `TODO_TEST_DB_DSN` to a disposable PostgreSQL instance and run the tests. Never use an existing production database for tests.
- Verify the container build and health when changing Docker or Compose. Review `git diff --check` before delivery.
