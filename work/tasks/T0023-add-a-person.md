---
id: T0023
title: Add a person and read them again
epic: E002
status: todo
depends: [T0019, T0022]
spec: [ONT-030, GEN-015, GEN-019, GEN-040, MAP-003, MAP-006]
decisions: [D0006, D0008, D0009, D0010]
---

## Goal

The server saves a new person with their names and sex, and gives one person with everything known about them.

## Scope

- Change: `server/internal/genealogy/`, `server/cmd/nothlir/`, a migration, `api/openapi.yaml`
- Leave alone: changing a person, the list of people, and relations

## Start here

- The tables are for people, names, forms of names, and sex. The sex is a claim too, so it has its own ID, status and version.
- No row for the sex means that it was left out. Do not save "unknown" as a value.
- The answer says which name is the main one. The client does not repeat the rule of GEN-015.
- Ask Trees for access through its Go interface, before reading anything.

## Acceptance criteria

- [ ] A person with a birth name in Ukrainian and English is saved, and is the same after the server starts again.
- [ ] GEN-040: a person without any name is saved.
- [ ] GEN-019: a person is saved with the sex male, female or other, or without it.
- [ ] GEN-015: without a choice, the main name is the birth name, or the first name if there is no birth name.
- [ ] ONT-030: the database refuses a name that points to a person in another tree.
- [ ] MAP-003: a person in a tree that the user can't see gives the same answer as a person who does not exist.
- [ ] MAP-006: one record of the change is saved together with the person.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
