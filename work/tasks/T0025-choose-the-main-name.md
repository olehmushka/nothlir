---
id: T0025
title: Choose the main name and delete a name
epic: E002
status: done
depends: [T0024]
spec: [GEN-015, GEN-040, MAP-006, MAP-009]
decisions: [D0009, D0010]
---

## Goal

The user's choice of the main name is saved, and a name that was added by mistake can be deleted.

## Scope

- Change: `server/internal/genealogy/`, a migration, `api/openapi.yaml`
- Leave alone: deleting a person

## Start here

- The choice belongs to the person and not to a claim, so the person needs a version for it.
- Let the database check that the main name belongs to the same person.

## Acceptance criteria

- [x] GEN-015: the chosen name is the main one, also when a birth name is added later.
- [x] GEN-015: when the chosen name is deleted, the rule for a person without a choice is used again.
- [x] GEN-040: the last name can be deleted, and the person stays without a name.
- [x] MAP-009: a choice or a delete with an old version is refused, and the answer holds the newer value.
- [x] MAP-006: the record of a deleted name holds the name with all its forms.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
