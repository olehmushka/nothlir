---
id: T0019
title: Change a tree and record every change
epic: E002
status: todo
depends: [T0018]
spec: [TRE-009, MAP-001, MAP-006, MAP-009]
decisions: [D0006, D0009, D0010]
---

## Goal

The name and the languages of a tree can be changed. Every change is recorded, and an old window can't replace a newer value.

## Scope

- Change: `server/internal/trees/`, `server/internal/platform/postgres/`, a migration, `api/openapi.yaml`
- Leave alone: a page or an address that shows the recorded changes

## Start here

- All contexts will use the table of changes. Its adapter goes in `server/internal/platform/postgres`, and each context defines its own port.
- The change and its record need the same transaction. Decide here how a use case opens one without knowing PostgreSQL, because later contexts copy it.
- The refused answer uses status 409 and holds the current tree, so that the client can show it.

## Acceptance criteria

- [ ] MAP-006: creating and changing a tree each write one record with the user, the time, the command and the value before.
- [ ] MAP-006: when the record can't be saved, the change is not saved either.
- [ ] MAP-009: a change with an old version is refused, and the answer holds the newer value.
- [ ] MAP-009: when two changes with the same version arrive at the same moment, exactly one is saved.
- [ ] MAP-001: only the packages of Trees write to the table of trees.
- [ ] TRE-009: the second language can be added, changed and removed.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
