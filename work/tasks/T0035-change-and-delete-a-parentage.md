---
id: T0035
title: Change and delete the link to a parent
epic: E003
status: todo
depends: [T0034]
spec: [ONT-020, ONT-021, ONT-022, MAP-006, MAP-009]
decisions: [D0009, D0010]
---

## Goal

The server changes the kind of a parentage, and deletes a parentage without touching the two people.

## Scope

- Change: `server/internal/genealogy/`, `api/openapi.yaml`
- Leave alone: unions

## Start here

- A change of the kind can break the same rules as a new link. Use the same check for both.
- The command that changes the sex of a person (T0024) can also break ONT-021, for every child of this person. It must take the lock for links from T0034 too.

## Acceptance criteria

- [ ] ONT-020: an adoptive link becomes a foster link, and a deleted link is gone, while both people stay.
- [ ] ONT-021, ONT-022: a change from adoptive to birth is refused when it gives a third birth parent or a circle.
- [ ] ONT-021: a change of sex that gives a child two birth mothers is refused with its own code. Without such a child, the same change is saved.
- [ ] MAP-009: a change or a delete with an old version is refused, and the answer has the current value.
- [ ] MAP-006: every change has one record with the value before.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
