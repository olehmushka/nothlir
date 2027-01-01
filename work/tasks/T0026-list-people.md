---
id: T0026
title: List the people of a tree
epic: E002
status: done
depends: [T0025]
spec: [GEN-050, MAP-003, MAP-007]
decisions: [D0006, D0009]
---

## Goal

The server gives the people of a tree in parts, sorted by surname, and stays fast in a very large tree.

## Scope

- Change: `server/internal/genealogy/`, a migration, `api/openapi.yaml`
- Leave alone: the filter

## Start here

- The order depends on the main name and on the main language of the tree. Sorting this for a million people on each request is too slow. Keep a
  table with one row for each person, ready for sorting, and update it in the same transaction as the person.
- This table can always be made again. Save in it the language that it was made for. When the tree now has another main language, make it again before
  the list is read. This is a rebuild, so it may read the whole tree.
- Ask for the next part with the last row of the part before, not with a number of rows to skip. Skipping is slow at the end of a long list.
- Use the PostgreSQL collation `uk-x-icu`. It sorts Ukrainian, Latin and Hebrew letters well with one index. Do not use `und-x-icu`, because it mixes
  `ґ` with `г`, and `ї` with `і`. The default order may depend on the computer.

## Acceptance criteria

- [x] GEN-050: people are sorted by surname and then by given name, and those without a surname come last.
- [x] GEN-050: Ukrainian surnames that start with `Г`, `Ґ`, `Е`, `Є`, `И`, `І`, `Ї` and `Й` come in the order of the alphabet.
- [x] GEN-050: reading all parts gives each person exactly once, also when many people have equal names.
- [x] A change of the main name moves the person at once. A change of the main language of the tree changes the names and the order.
- [x] Each row has the main name in the main language, and in the second language when there is one.
- [x] MAP-003: the list of a tree that the user can't see gives the same answer as a tree that does not exist.
- [x] MAP-007: a test shows from the query plan that a part of the list is read through an index.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
