---
id: T0032
title: Measure people and the list with a million people
epic: E002
status: todo
depends: [T0027]
spec: [GEN-050, GEN-051, MAP-007]
decisions: [D0006, D0010]
---

## Goal

A repeatable test proves that the real tables of people are fast in a very large tree.

## Scope

- Change: `server/internal/measure/`, `server/cmd/measure/`, and indexes in a new migration if a read is too slow
- Leave alone: the test of four generations. It gets the real tables in E003

## Start here

- The command must not touch the data of a user. The migrations write to the schema `nothlir`, so create a separate database for the test, as
  `postgrestest` does, and delete it at the end.
- Load the invented people with the copy command of PostgreSQL. Then make the table for the list with the same code that the application uses.
- Read through the ports of Genealogy, not with queries written only for the test.
- The invented names are few, so many people have equal names. This is a hard case for the list, and is wanted.

## Acceptance criteria

- [ ] MAP-007: with one million people, the slowest of 200 reads takes under one second, for each of these: one person, the first part of the list, a part
  from the middle, and the filter with one letter and with a surname. The command fails if not.
- [ ] GEN-050, GEN-051: a test with a small tree proves that these reads return the right people.
- [ ] The command prints the middle, 95% and slowest time of each read, and the time to make the table for the list.
- [ ] The database of the test is deleted at the end, also when a read fails.
- [ ] CI runs the command with one million people.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -count=1 ./...
NOTHLIR_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server run ./cmd/measure -people 1000000
docker stop nothlir-test
go -C tools/work run . check
```
