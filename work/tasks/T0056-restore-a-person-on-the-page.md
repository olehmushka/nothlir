---
id: T0056
title: Restore a person on the page
epic: E003
status: todo
depends: [T0054, T0055]
spec: [GEN-026, MAP-010, MAP-011]
decisions: [D0007, D0012]
---

## Goal

The user takes back a deletion at once, or later from a list.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: undo of other changes

## Start here

- After a deletion, a short message with the button "Restore" stays on the page for some seconds. It must not disappear while it has the focus or the mouse is on it.
- The list of deleted people is a part of the tab People. It has the name and the day of the deletion, in the format of the user's language.

## Acceptance criteria

- [ ] GEN-026: after Antony is deleted, one press brings him back with his union and his parents.
- [ ] GEN-026: the list shows all deleted people, and restoring from it opens the tree around the person.
- [ ] GEN-026: when a link does not come back, the page names the other person and the reason, in all three languages (MAP-011).
- [ ] The list says so when nobody is deleted.
- [ ] MAP-010: the message and the list work by touch on a phone 360 pixels wide.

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
