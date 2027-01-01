---
id: T0050
title: Link someone who is already in the tree
epic: E003
status: todo
depends: [T0049]
spec: [GEN-010, GEN-051, ONT-021, ONT-022, ONT-023, ONT-027]
decisions: [D0007]
---

## Goal

In the form for a relative, the user can choose someone who is already in the tree.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: the server

## Start here

- The list of people already has a filter by the start of a name. Use the same question to the server, with a list that is read in parts.
- Many people have equal names. Until E004 brings the years, show both languages of the name. Do not show the person from whom the form was opened.
- For a union that exists, the answer of the server holds it. Show the couple instead of only an error.

## Acceptance criteria

- [ ] GEN-010, GEN-051: the user finds Antony by the start of his name, and makes him a partner of Ann.
- [ ] ONT-027: a browser test enters the whole family through the tree only, and sees nine people.
- [ ] ONT-022: making Ann a parent of her father is refused, and the page says why.
- [ ] ONT-021: a third birth parent is refused, and the page offers another kind of link.
- [ ] ONT-023: for a couple that exists, the page shows it.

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
