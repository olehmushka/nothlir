---
id: T0037
title: Make two birth parents a couple
epic: E003
status: todo
depends: [T0035, T0036]
spec: [GEN-012, MAP-006]
decisions: [D0010]
---

## Goal

When a person gets a second birth parent, the server creates the union of the two parents if there is none.

## Scope

- Change: `server/internal/genealogy/`
- Leave alone: `api/openapi.yaml`, except a description. No new command is needed

## Start here

- There are two ways to a second birth parent: a new link, and a link whose kind changes to birth.
- The union and the link are saved together, or neither is. The union has its own record in the table of changes, made by the same user.
- The import in M03 must not do this. So put it in the command of the user, and not in the store.

## Acceptance criteria

- [ ] GEN-012: both examples of the requirement hold.
- [ ] GEN-012: the union is also created when an adoptive link becomes a birth link.
- [ ] GEN-012: an existing union of the two parents keeps its kind. A union that the user deleted is not created again, also for another child of the two.
- [ ] MAP-006: the new union has its own record.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
