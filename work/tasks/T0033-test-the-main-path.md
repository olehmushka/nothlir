---
id: T0033
title: Test recording people from start to end
epic: E002
status: done
depends: [T0030, T0031, T0032]
spec: [GEN-015, GEN-041, GEN-051, ONT-040, MAP-006]
decisions: []
---

## Goal

One browser test follows a user through everything in E002, so that later epics can't break it without notice. Then E002 is closed.

## Scope

- Change: `e2e/`, `.github/workflows/e2e.yml`, `work/epics/E002-record-people.md`
- Leave alone: the application. A problem that the test finds is a bug with its own pull request

## Start here

- Use invented people only. Each test creates its own tree, so that tests do not disturb each other.
- The restart needs a command outside the browser: `docker compose restart server`. Wait until the server is healthy again.

## Acceptance criteria

- [x] ONT-040: the test creates a tree, and adds Olena with the Ukrainian and the English form of her birth name.
- [x] GEN-041, GEN-015: it adds her married name, makes it the main one, and sees it in the list.
- [x] GEN-051: it finds her by the start of her birth name.
- [x] After a restart of the server, everything is still there.
- [x] MAP-006: after the test, the table of changes has a record for each step.
- [x] Every line under "Done when" in E002 is proved by a named test, and E002 has `status: done`.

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
