---
id: T0010
title: Test the application in a real browser
epic: E001
status: done
depends: [T0007, T0009]
spec: [MAP-010, MAP-011, MAP-012]
decisions: [D0007]
---

## Goal

A test opens the whole application in a browser, as a user does. Every later epic adds its main path here.

## Scope

- Change: `e2e/`, a new CI workflow in `.github/workflows/`
- Leave alone: the application itself. If the test finds a bug, report it

## Start here

- Use Playwright, in its own folder with its own `package.json`. Start the application with `docker compose up`, so that the
  command from T0009 is tested too.
- Find things on the page as a user does, by role and text. Do not wait for a fixed time.
- Keep this suite small. Details belong in the tests of `web/` and `server/`.
- When a test fails in CI, keep its screenshot and trace.

## Acceptance criteria

- [x] The page opens and shows that the server and the database work.
- [x] MAP-011: the user changes between the three languages, and the choice is still there after the page is opened again.
- [x] MAP-012: in Hebrew, the heading is on the right side of the screen.
- [x] MAP-010: on a screen 360 pixels wide, no page can be moved sideways in any of the three languages.
- [x] CI runs the test on every pull request.

## Verify

```sh
docker compose up --build --detach --wait
npm --prefix e2e ci
npm --prefix e2e test
docker compose down
go -C tools/work run . check
```
