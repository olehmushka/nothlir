---
id: T0054
title: Restore a deleted person
epic: E003
status: done
depends: [T0052]
spec: [GEN-026, GEN-017, ONT-021, ONT-022, ONT-023, MAP-003, MAP-006]
decisions: [D0009, D0010, D0012]
---

## Goal

The server lists the deleted people of a tree and restores one of them with the links.

## Scope

- Change: `server/internal/genealogy/`, `api/openapi.yaml`
- Leave alone: `web/`

## Start here

- The list has the newest deletion first and is read in parts, like the list of people.
- Restoring takes the lock for links, and uses the checks of the rules from T0034 and T0036.
- Two birth links can each be allowed alone, and break a rule together. So add the links one by one, in the order in which they were made.
- Restoring never creates a union by itself, because nobody entered a new parent.

## Acceptance criteria

- [x] GEN-026: the example with Ann and Antony holds, in both orders.
- [x] GEN-026, ONT-022: Alice is the mother of Bob, and Bob is the father of Ann. Bob is deleted, and then Ann becomes a birth parent of Alice. Restoring
  Bob does not make a circle, and the answer names the link that did not come back.
- [x] GEN-026, ONT-021: when Ann got two other birth parents in the meantime, the old link does not come back, and the answer names it.
- [x] The restored person is in the list, the filter and the tree view again, with the same names and the same main name.
- [x] MAP-003: restoring a person who is not deleted, or who is in a tree that the user can't see, gives the answer for a person who does not exist.
- [x] MAP-006: restoring has one record, and so has each link that did not come back.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
