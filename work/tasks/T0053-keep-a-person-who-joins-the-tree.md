---
id: T0053
title: Keep a person who joins two parts of a tree
epic: E003
status: todo
depends: [T0052]
spec: [GEN-025, GEN-040, MAP-006, MAP-007]
decisions: [D0009, D0010]
---

## Goal

Before a deletion, the server says if people lose their path to each other, and can remove only the names and the sex of the person.

## Scope

- Change: `server/internal/genealogy/`, `api/openapi.yaml`
- Leave alone: `web/`

## Start here

- People lose their path when two relatives of the person can't reach each other any more without the person. Any kind of parentage and every union is a path.
- Start a search from each relative, and let all searches take turns. Stop as soon as they all have met, or when one of them has no one left to visit. Then a small cut-off
  part is found fast, also in a very large tree.
- Put the limit in one constant. 10,000 people is a good start. Read the people in steps, one query for each step and not for each person.
- Removing the names and the sex is one command. Each of them has its own record, as if the user had deleted them one by one.

## Acceptance criteria

- [ ] GEN-025: for Chen between Bob and Maya, the answer says that people lose their path. After the names are removed, Bob is still the grandfather of Maya.
- [ ] GEN-025: for a child without children, the answer says that nobody loses a path.
- [ ] GEN-025: Chen and Nicole have a daughter. Without Nicole, her parents can still be reached through Antony and Ann, so nobody loses a path.
- [ ] GEN-025, MAP-007: when the limit is reached, the answer says "not known", and it comes in under one second.
- [ ] GEN-040: the person stays without a name and without a sex, and is in the list as a person without a name.
- [ ] MAP-006: each removed value has its record.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
