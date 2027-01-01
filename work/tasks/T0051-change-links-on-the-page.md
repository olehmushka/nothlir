---
id: T0051
title: Change and delete links on the page
epic: E003
status: todo
depends: [T0036, T0048]
spec: [GEN-012, ONT-020, ONT-021, MAP-009, MAP-010]
decisions: [D0007]
---

## Goal

In the panel, the user changes the kind of a link or of a couple, and deletes a link.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: deleting a person, which comes in later tasks

## Start here

- Follow the deletion of a name in E002: a question first, and then the focus goes to a place that still exists.
- The question says that both people stay in the tree. After the deletion, one of them may not be in the view any more.
- A union that the application made by itself has the kind "not known". Say this in plain words, so that the user understands that no marriage was entered.

## Acceptance criteria

- [ ] ONT-020: the user changes a birth link to an adoptive one, and sees it at once in the panel.
- [ ] ONT-021: when a change is refused, the page says why and shows the old value.
- [ ] GEN-012: the user changes a couple from "not known" to marriage, and deletes another couple. The children keep both parents.
- [ ] MAP-009: a change of an old value shows the newer one, as for names.
- [ ] MAP-010: all of this works by touch on a phone 360 pixels wide.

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
