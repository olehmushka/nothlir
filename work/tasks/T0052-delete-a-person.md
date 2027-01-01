---
id: T0052
title: Delete a person
epic: E003
status: todo
depends: [T0038, T0040, T0041]
spec: [GEN-012, GEN-017, ONT-027, KIN-026, MAP-003, MAP-006, MAP-007, MAP-009]
decisions: [D0006, D0009, D0010, D0012]
---

## Goal

The server says which links a deletion would cost, and deletes a person so that nobody else is lost.

## Scope

- Change: `server/internal/genealogy/`, a migration, `api/openapi.yaml`
- Leave alone: restoring (T0054), and the offer to keep a person without a name (T0053)

## Start here

- The relatives from T0040 are almost the answer to "which links". Brothers and sisters are not links, so they are not in it.
- A new link can appear after the user saw the question. So the command carries the IDs of the links that the user saw. If they are not the current ones, it is
  refused and the answer has the current links.
- The deletion takes the lock for links from T0034, because another change could add a link at the same time.
- The list of people and its filter have their own tables. The person must leave them too, and must not come back when the list is made again.
- When the first person of the tree (T0041) is deleted, the tree needs another one: the person who was added first among the others.

## Acceptance criteria

- [ ] GEN-017, ONT-027: the answer before the deletion of Antony has his union and his two parents. After it, eight people stay and Ann has one union.
- [ ] GEN-017: Kevin, who has no other links left after his family is deleted, stays in the tree.
- [ ] MAP-003: a deleted person gives the same answer as one who does not exist, for reading, for each change and for a new link.
- [ ] The deleted person is not in the list, in the filter, in the tree view or among the relatives of anybody.
- [ ] KIN-026: after the first person is deleted, the tree has another first person. With nobody left, it has none.
- [ ] GEN-012: a union that is hidden in this way does not count as deleted by the user.
- [ ] MAP-009: a deletion with an old list of links is refused, with the current links in the answer.
- [ ] MAP-006: the deletion has one record.
- [ ] MAP-007: the measurements with a million people still pass.
- [ ] A test fails when code outside the named places reads the tables of people or links without the views.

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
