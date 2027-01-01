---
id: T0036
title: Make two people a couple
epic: E003
status: todo
depends: [T0034]
spec: [ONT-023, ONT-024, ONT-030, ONT-031, GEN-012, MAP-003, MAP-006, MAP-009]
decisions: [D0006, D0008, D0009, D0010]
---

## Goal

The server adds a union of two people who are already in the tree, changes its kind, and deletes it.

## Scope

- Change: `server/internal/genealogy/`, a migration, `api/openapi.yaml`
- Leave alone: creating a union by itself for two parents (T0037), and the state of a union, which needs events (E004)

## Start here

- The kind of a union is a claim, like the sex of a person in T0023. When it is "not known", there is no row for it.
- "Alice and Bob" is the same couple as "Bob and Alice". Let the database itself refuse the second union.
- GEN-012 says that a deleted union is not created again by itself. So the server must remember the two people of a deleted union. It forgets them when the
  user adds the union again. Only the memory is part of this task.
- Keep the order in which the unions of a person were added. The page needs it, to suggest the last partner as the other parent.

## Acceptance criteria

- [ ] ONT-023: Ann has two unions at the same time. A second union of Ann and Antony is refused in both orders, and the answer has the existing one.
- [ ] ONT-023: two people of the same sex, or without a sex, can have a union.
- [ ] ONT-024: a person without a name can be a partner.
- [ ] ONT-031: nobody can be their own partner. ONT-030, MAP-003: a person from another tree gives the same answer as a person who does not exist.
- [ ] GEN-012: after a union is deleted, the two people and their links to children stay.
- [ ] MAP-009, MAP-006: a change with an old version is refused with the current value, and every change has one record with the value before.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
