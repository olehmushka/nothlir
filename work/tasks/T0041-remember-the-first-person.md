---
id: T0041
title: Remember who is shown first in a tree
epic: E003
status: done
depends: []
spec: [KIN-026, MAP-003, MAP-006, MAP-009]
decisions: [D0006, D0009, D0010]
---

## Goal

The server says around which person a tree opens, and the user can choose another one.

## Scope

- Change: `server/internal/genealogy/`, a migration, `api/openapi.yaml`
- Leave alone: the Trees context, because it does not know what is inside a tree

## Start here

- Until the user chooses, it is the person who was added first. The table of people has no order of adding now, so this task must save it or the
  first person. An ID is not a promise of order.
- Trees with people already exist, so the migration must give them a first person too. For them, the table of changes knows who was added first.
- Nobody is first in an empty tree. This is a normal answer and not an error.

## Acceptance criteria

- [x] KIN-026: an empty tree has no first person. After two people are added, it is the one who was added first.
- [x] KIN-026: the user chooses the second person, and this stays after the server starts again.
- [x] A tree that was made before the migration has the right first person after it.
- [x] MAP-009, MAP-006: a choice with an old version is refused with the current value, and every choice has one record.
- [x] MAP-003: a tree that the user can't see gives the same answer as one that does not exist.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
