---
id: T0057
title: Test linking a family from start to end
epic: E003
status: done
depends: [T0042, T0050, T0051, T0056]
spec: [ONT-020, ONT-022, ONT-027, GEN-017, GEN-026, KIN-020, KIN-025, MAP-006, MAP-010]
decisions: []
---

## Goal

One browser test builds a family as a user does, so that later epics can't break it without notice. Then E003 is closed.

## Scope

- Change: `e2e/`, `work/epics/E003-link-families.md`
- Leave alone: the application. A problem that the test finds is a bug with its own pull request

## Start here

- Follow the main path of E002 in `main-path.spec.ts`. Both restart the server, so they can't run at the same time.
- Use names from ONT-027 only. Each test creates its own tree.

## Acceptance criteria

- [x] ONT-027, KIN-020: the test enters the whole family from an empty tree, only through the tree, and sees nine people and both partners of Ann.
- [x] ONT-020: it adds adoptive parents to a person who has birth parents.
- [x] ONT-022: it tries to make a person their own ancestor and sees the reason.
- [x] GEN-017, GEN-026: it deletes Antony, sees eight people, restores him and sees nine with the same links.
- [x] After a restart of the server, everything is still there, and the table of changes has a record for each step (MAP-006).
- [x] KIN-025, MAP-010: the family is also shown on a phone 360 pixels wide in Hebrew, and a relative is added there by touch.
- [x] Every line under "Done when" in E003 is proved by a named test, and E003 has `status: done`.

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
