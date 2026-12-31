---
id: T0012
title: Measure reading four generations from a million people
epic: E001
status: done
depends: [T0003, T0011]
spec: [MAP-007, ONT-027]
decisions: [D0006]
---

## Goal

We know from a repeatable test that PostgreSQL is fast enough for the tree view, before the real tables are designed.

## Scope

- Change: `server/internal/measure/`, `server/cmd/measure/`, the CI workflow of the server
- Leave alone: migrations. The tables of this test are not the tables of the application

## Start here

- The command is `go -C server run ./cmd/measure -people 1000000`. It creates its own schema in the database from `NOTHLIR_DATABASE_URL`, loads an
  invented tree, reads it, prints the times and deletes the schema.
- Load with the copy command of PostgreSQL, not with one insert for each person.
- One read is a centre person with four generations of ancestors, four of descendants, and the partners of all of them, with names. Use recursive
  queries. The same person can be reached by two paths and must come back once.
- In an earlier test, PostgreSQL loaded a million people in about 6 seconds, and read four generations in a few milliseconds. If your
  numbers are far from this, look for a missing index or old statistics.
- E003 brings the real tables. Say in a comment that this test should then use them.

## Acceptance criteria

- [x] A test with the family in ONT-027 as data proves that a read returns the right people, each once.
- [x] The command prints the number of people, the time to load, and the middle, 95% and slowest time for 200 random people.
- [x] MAP-007: with one million people, the slowest of the 200 reads takes under one second. The command fails if not.
- [x] The schema of the test is deleted at the end, also when a read fails.
- [x] CI runs the command with one million people.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -count=1 ./...
NOTHLIR_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server run ./cmd/measure -people 1000000
docker stop nothlir-test
go -C tools/work run . check
```
