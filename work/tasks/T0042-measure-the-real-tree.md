---
id: T0042
title: Measure the tree view with a million people
epic: E003
status: done
depends: [T0039, T0040]
spec: [MAP-007, KIN-020, KIN-022]
decisions: [D0006]
---

## Goal

The repeatable test reads the tree view and the relatives from the real tables, in a tree with a million people.

## Scope

- Change: `server/internal/measure/`, `server/cmd/measure/`, and indexes in a new migration if a read is too slow
- Leave alone: the tests of speed for one person and for the list

## Start here

- The test of four generations from T0012 uses its own tables. Replace them with the real ones and keep the four generations,
  because MAP-007 asks for them. So ask the port of Genealogy with a limit of four links, and not the three of the page.
- Load the links with the copy command of PostgreSQL, as `LoadPeople` does for people.
- Look also at the largest view, not only at the time. In invented villages, relatives marry often.

## Acceptance criteria

- [x] MAP-007: with one million people, the slowest of 200 reads takes under one second, for each of these: the tree view, the relatives of a person, and four
  generations. The command fails if not.
- [x] KIN-020, KIN-022: a test with a small tree proves that these reads return the right people.
- [x] The command prints the middle, 95% and slowest time of each read, and the size of the largest view.
- [x] The separate tables of T0012 are gone, and CI still runs the command with one million people.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
NOTHLIR_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server run ./cmd/measure -people 1000000
docker stop nothlir-test
go -C tools/work run . check
```
