---
id: T0003
title: Connect the server to PostgreSQL
epic: E001
status: todo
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
- Two servers may start at the same time. `goose` can lock the database for this, but the lock must be turned on.

## Acceptance criteria

- [ ] The server applies new migrations when it starts, and a second start changes nothing.
- [ ] Two servers that start together on an empty database both start.
- [ ] `GET /api/health` returns status 200 and `{"status":"ok"}` when the database answers. It returns 503 and `{"status":"database unavailable"}` when it does not.
- [ ] If the database cannot be reached at the start, the program stops with a clear error that does not show the password.
- [ ] In CI, the database tests fail when `NOTHLIR_TEST_DATABASE_URL` is missing.

## Verify

```sh
go -C server vet ./...
NOTHLIR_TEST_DATABASE_URL=<address of an empty database> go -C server test ./...
go -C tools/work run . check
```
