---
id: T0038
title: Add a relative in one step
epic: E003
status: todo
depends: [T0037]
spec: [ONT-027, GEN-010, GEN-011, GEN-012, GEN-018, ONT-020, ONT-021, ONT-023, MAP-006]
decisions: [D0008, D0009, D0010]
---

## Goal

One command adds a parent, child, partner, brother or sister of a person, either a new person or one who is already in the tree, with all links.

## Scope

- Change: `server/internal/genealogy/`, `api/openapi.yaml`
- Leave alone: `web/`. The page suggests the other parent and the sex. Friends and other links come in M02

## Start here

- The command carries the person to start from, what the relative is to them, and either the values of a new person or the ID of an existing one.
  For a child, it also has the other parent, or none, and the kind. For a brother or sister, it has the shared parents.
- Use the rules and commands from T0034 to T0037 inside one transaction. Do not write the rules a second time.
- A brother or sister gets the same kind of link to a shared parent as the first child has.
- A parent without a name who is made for two children is a new person, so they are also in the list of people and in the records.

## Acceptance criteria

- [ ] GEN-010: a new parent, child, partner, brother and sister are each added in one step. The same works with an existing person.
- [ ] GEN-010: when one link is refused, nothing is saved, also not the new person or a record.
- [ ] GEN-011: a brother with only one shared parent is a half-brother. Without known parents, one parent without a name is created for both.
- [ ] GEN-012: a new child with two birth parents who are no couple makes them one.
- [ ] GEN-018: a new daughter is saved as female and as a child.
- [ ] The family in ONT-027 can be entered only with this command, after the first person. It then has nine people, five unions and eight parentages.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
