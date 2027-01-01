---
id: T0031
title: Show the list of people on the page
epic: E002
status: done
depends: [T0027, T0029]
spec: [GEN-050, GEN-051, MAP-010, MAP-012]
decisions: [D0007, D0009]
---

## Goal

The user opens a tree, sees its people, and finds a person by the start of a name.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: the tree view. In E005 it becomes the main page of a tree, so give the list its own address and only point the tree to it for now

## Start here

- React Aria has a list that draws only the visible rows. The list must stay smooth after the user has loaded many parts.
- Wait a moment after the last typed letter before asking the server, and ignore answers to older questions.
- Keep the filter in the address, so that "back" from a person returns to the same list.

## Acceptance criteria

- [x] GEN-050: the list shows names in the main and the second language, and loads more people when the user moves down.
- [x] GEN-051: typing the start of a name filters the list. When nobody is found, the page says so.
- [x] A slow answer to an older question never replaces a newer one.
- [x] An empty tree offers to add the first person.
- [x] A person who was just added or changed is in the right place in the list.
- [x] MAP-010, MAP-012: the list is in the browser tests for phone width and all three languages.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web run check:messages
npm --prefix web test
npm --prefix web run build
docker compose up --build --detach --wait
npm --prefix e2e ci
npm --prefix e2e test
docker compose down
go -C tools/work run . check
```
