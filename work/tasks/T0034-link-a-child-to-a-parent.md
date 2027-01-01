---
id: T0034
title: Link a child to a parent
epic: E003
status: todo
depends: []
spec: [ONT-020, ONT-021, ONT-022, ONT-030, ONT-031, MAP-003, MAP-006]
decisions: [D0006, D0008, D0009, D0010]
---

## Goal

The server links two people who are already in the tree as child and parent, with the kind of the parentage, and refuses a link that breaks a rule.

## Scope

- Change: `server/internal/genealogy/`, a migration, `api/openapi.yaml`
- Leave alone: changing and deleting a parentage (T0035), unions (T0036), and adding a new person together with a link (T0038)

## Start here

- A parentage is a claim, so follow the names from T0023 for its ID, status, version and record.
- The same two people can have two links of different kinds, for example birth and genetic. Two links of the same kind are refused.
- Two changes at the same time can make a circle together, while each one alone is allowed. Locking one person, as D0010 says, is not enough here. So
  all changes of links in one tree wait for each other. Always take this lock before the locks of people and of the list, or two changes can
  wait for each other forever.
- Look for a circle by going up from the new parent, with one recursive query. Do not read the whole tree.
- A parent with an unknown or other sex is never a second mother or father, but still counts as one of the two birth parents.

## Acceptance criteria

- [ ] ONT-020: a child can have two birth parents and two adoptive parents at the same time.
- [ ] ONT-021: a third birth parent and a third genetic parent are refused. So are a second birth mother and a second birth father.
  Each has its own code in the answer.
- [ ] ONT-022: Ann can't become a birth parent of Bob when Bob is her parent or her great-grandfather. As an adoptive parent, she can.
- [ ] ONT-022: two such links, sent at the same time, never make a circle.
- [ ] ONT-031: nobody can be their own parent, with any kind.
- [ ] ONT-030, MAP-003: a person from another tree gives the same answer as a person who does not exist.
- [ ] MAP-006: a new link has one record, and a refused one has none.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
