---
id: T0040
title: Read the relatives of a person
epic: E003
status: todo
depends: [T0039]
spec: [KIN-004, KIN-027, ONT-020, MAP-003]
decisions: [D0009]
---

## Goal

The server answers with the parents, partners, children, brothers and sisters of one person, for the panel next to the tree.

## Scope

- Change: `server/internal/kinship/`, `api/openapi.yaml`
- Leave alone: all other relations, such as uncle or cousin. They come later

## Start here

- The view from T0039 is not enough for the panel, because a person at its edge has relatives outside it.
- The panel changes and deletes links, so each link comes with its ID, kind and version.
- A brother or sister is never stored. They share at least one parent. Say which parents are shared, and if a parent is missing, so that the page can say
  "half" or "not known if full or half".
- The server sends no words for users, such as "brother". The page chooses them from the sex.

## Acceptance criteria

- [ ] ONT-020: parents come with the kind of their link, also when one person is linked in two ways.
- [ ] KIN-027: both unions of Ann come in the order in which they were added, and each child comes with the other parent.
- [ ] KIN-004: both examples of the requirement hold.
- [ ] MAP-003: a person that the user can't see gives the same answer as one that does not exist.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
