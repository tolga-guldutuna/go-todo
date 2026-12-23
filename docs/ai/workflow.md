# Development workflow

## Before editing

1. Read `AGENTS.md` and inspect `git status --short`.
2. Locate the affected handler, service and repository code. Check the existing Swagger contract and migration before changing behavior.
3. Verify dependency versions against upstream registries or release notes. Preserve local `.env` and existing database volumes.

## Verification

```sh
go mod tidy
go generate ./...
gofmt -l .
go vet ./...
go test -race ./...
go mod verify
go tool govulncheck ./...
```

Check that Go formatting is clean and that rerunning generation does not change `go.mod`, `go.sum` or generated Swagger files. Set `TODO_TEST_DB_DSN` to a disposable PostgreSQL database to execute real CRUD, concurrent updates and legacy nullable row coverage. CI provisions PostgreSQL and performs these checks plus a Docker build.

## Container changes

Run `docker compose config --quiet` and `docker compose up --build --wait` from the repository root. Smoke-test health, Swagger, CREATE, GET, PUT, DELETE and list operations. Check persisted data after recreation if changing runtime or storage configuration. Choose a unique Compose project name and unused host port when testing alongside other applications.

Before delivery run `git diff --check`, review changed and untracked files and report the actual checks, outcomes and remaining limitations. The optional Git hooks can be enabled using `git config core.hooksPath .githooks`.
