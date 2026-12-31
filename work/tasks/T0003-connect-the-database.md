---
id: T0003
title: Connect the server to PostgreSQL
epic: E001
status: done
depends: [T0001]
spec: []
decisions: [D0006]
---

## Goal

The server connects to PostgreSQL, applies its migrations when it starts, and says in the health answer if the database works.

## Scope

- Change: `server/`, the CI workflow of the server
- Leave alone: tables for the domain. They come in E002

## Start here

- Put the connection and the migrations in `server/internal/platform/postgres/`. The SQL files are embedded in the program.
- The first migration only has to prove that migrations work. It may create an empty schema named `nothlir`.
- `NOTHLIR_DATABASE_URL` holds the address of the database. Never write it to a log, because it can hold a password.
- Tests use a real PostgreSQL from `NOTHLIR_TEST_DATABASE_URL`. Without the variable they are skipped on a developer's
  computer, but must fail in CI. In CI, PostgreSQL runs as a service of the workflow.
- `NOTHLIR_DATABASE_URL` has no default. Without it, the program stops with an error that names the variable.
- The three tests in `server/cmd/nothlir/main_test.go` start the whole application, and must still run without PostgreSQL. Let them replace
  the database part, as `newApp` already allows. Two of them start the program again through `TestMain`, so `run` must accept the options too.
- Each test that needs an empty database creates its own one on the test server, and deletes it at the end.
- Two servers may start at the same time. `goose` can lock the database for this, but the lock must be turned on.

## Acceptance criteria

- [x] The server applies new migrations when it starts, and a second start changes nothing.
- [x] Two servers that start together on an empty database both start.
- [x] `GET /api/health` returns status 200 and `{"status":"ok"}` when the database answers. It returns 503 and `{"status":"database unavailable"}` when it does not.
- [x] If the database cannot be reached at the start, the program stops with a clear error that does not show the password.
- [x] Without `NOTHLIR_DATABASE_URL`, the program stops with an error that names the variable.
- [x] The three tests that exist in `server/cmd/nothlir/main_test.go` still pass without PostgreSQL, and are not skipped.
- [x] In CI, the database tests fail when `NOTHLIR_TEST_DATABASE_URL` is missing.

## Verify

```sh
go -C server vet ./...
go -C server test ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
