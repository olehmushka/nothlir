---
id: T0027
title: Filter the list by the start of a name
epic: E002
status: done
depends: [T0026]
spec: [GEN-050, GEN-051, MAP-007]
decisions: [D0006, D0009]
---

## Goal

The list of people can show only those with a name that starts with a given text.

## Scope

- Change: `server/internal/genealogy/`, a migration, `api/openapi.yaml`
- Leave alone: other alphabets, spelling mistakes and the middle of a name. Search does this in M04

## Start here

- An index for the start of a text needs `text_pattern_ops` or the collation `C`. The index for sorting does not help here.
- The signs `%`, `_` and `\` have a meaning in `LIKE`. The user can type them.
- A short text such as "k" can match a large part of the tree. The first part of the list must still be fast.

## Acceptance criteria

- [x] GEN-051: Olena, born Koval and married Bondar, is found by "bon", "kov" and "ole", and is in the list once.
- [x] GEN-051: a form in any language is found, and "КОВ" finds "Коваль".
- [x] GEN-050: the filtered list has the same order, and its parts give each person exactly once.
- [x] A text with `%`, `_` or `\` finds only names that start with exactly these signs.
- [x] MAP-007: with 100,000 invented people, the first part takes under 100 milliseconds for one letter and for a whole surname. The pull request shows
  the numbers.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
