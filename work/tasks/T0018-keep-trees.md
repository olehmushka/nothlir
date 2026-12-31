---
id: T0018
title: Create trees on the server
epic: E002
status: todo
depends: [T0017]
spec: [TRE-001, TRE-008, TRE-009, MAP-002, MAP-003]
decisions: [D0005, D0006, D0008, D0009, D0010]
---

## Goal

The server can create a tree, give one tree, and list the trees of the user. This is the first context, so later ones copy its shape.

## Scope

- Change: `server/internal/trees/`, `server/internal/shared/`, `server/cmd/nothlir/`, a migration, `api/openapi.yaml`
- Leave alone: invitations, the Viewer role, and the person shown first

## Start here

- Put the domain with its ports in `server/internal/trees`, and the adapters in `postgres` and `http` below it. Only `cmd/nothlir` knows `uber.fx`.
- `server/internal/shared` holds the types that all contexts share. Now it is only the ID.
- The local user has a fixed ID, written in the code. Handlers get the user from a port, because sign-in replaces it later.
- Other contexts will ask "may this user read or change this tree?". Offer this as a Go interface of Trees.
- A language is a code such as `uk`. Check that it is well formed, but do not limit it to the languages of the interface.
- Tests get a database from `postgrestest`.

## Acceptance criteria

- [ ] TRE-001, TRE-008: a new tree has exactly one owner, the local user.
- [ ] TRE-009: a tree is saved with a main language, and with or without a second one. Equal or malformed languages are refused.
- [ ] A tree with an empty name is refused with a code.
- [ ] MAP-002: the application creates the ID, as D0008 says.
- [ ] MAP-003: for a user who is not a member, a tree gives the same answer as a tree that does not exist.
- [ ] A test fails when the domain package imports storage, network or `uber.fx`.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
