---
id: T0024
title: Change the names and the sex of a person
epic: E002
status: done
depends: [T0023]
spec: [ONT-040, GEN-019, GEN-041, MAP-006, MAP-009]
decisions: [D0009, D0010]
---

## Goal

The server can add a name to a person, change a name with its forms, and set, change or clear the sex.

## Scope

- Change: `server/internal/genealogy/`, `api/openapi.yaml`
- Leave alone: choosing the main name and deleting a name. They are T0025

## Start here

- One command changes a whole name with all its forms, so that a half-saved name can't exist.
- Follow the change of a tree from T0019 for the version, the transaction and the answer with status 409.
- When the sex was left out, there is no version yet. Two windows that both set it for the first time are also a conflict of two changes.

## Acceptance criteria

- [x] GEN-041: a married name is added to a person with a birth name, and both are kept.
- [x] ONT-040: a form can be added, changed and removed, and another form can become the original. Removing the last form is refused.
- [x] GEN-019: the sex can be set, changed and cleared.
- [x] MAP-009: a change of a name with an old version is refused, and the answer holds the newer name. The same is true for the sex, also when it is set
  for the first time.
- [x] MAP-009: two windows can change two different names of one person, and both changes are saved.
- [x] MAP-006: every change has one record with the value before.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
