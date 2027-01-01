---
id: T0039
title: Read the tree around a person
epic: E003
status: done
depends: [T0034, T0036]
spec: [ONT-022, KIN-020, KIN-022, KIN-024, KIN-029, ONT-027, MAP-003, MAP-007]
decisions: [D0009, D0011]
---

## Goal

The server answers with everyone within three links of a person, the links between them, and the generation of each one.

## Scope

- Change: `server/internal/kinship/` (new), `server/internal/genealogy/`, `server/cmd/nothlir/`, `api/openapi.yaml`
- Leave alone: `web/`. Opening branches and the marks for hidden relatives come in E005

## Start here

- This is the first code of the Kinship context. It asks Genealogy and Trees through Go interfaces, and never reads their tables.
- Genealogy needs one new question: the people and links around a person. Answer it with a few queries for the whole view, not with one query for each person.
- The limit of links comes from the epic. Make it one constant.
- The answer has all links between the shown people, also those that were not needed to reach them.
- An adoptive link may make a circle, because ONT-022 allows it. Calculating the generations must still end.
- Each person has the main name in the main and the second language of the tree, as in the list of people from T0026.

## Acceptance criteria

- [x] KIN-020, ONT-027: around Ann, all nine people come back, each one once, with five unions and eight parentages.
- [x] KIN-022: both partners of Ann are there, and each child comes with all links to their shown parents.
- [x] KIN-029: the example of the requirement holds. The chosen person is always in generation 0, parents are in -1 and children in +1.
- [x] A person who is four links away is not in the answer.
- [x] The answer also comes when two people are adoptive parents of each other.
- [x] KIN-024: each name comes in both languages, when both exist.
- [x] MAP-003: a person or a tree that the user can't see gives the same answer as one that does not exist.
- [x] MAP-007: a test shows from the query plan that the links are read through an index, in both directions.

## Verify

```sh
go -C server vet ./...
docker run --rm --detach --name nothlir-test --env POSTGRES_PASSWORD=test --publish 127.0.0.1:54320:5432 docker.io/library/postgres:18
until docker exec nothlir-test pg_isready --host 127.0.0.1; do sleep 1; done
NOTHLIR_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54320/postgres?sslmode=disable' go -C server test -race -count=1 ./...
docker stop nothlir-test
go -C tools/work run . check
```
