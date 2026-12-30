---
id: T0002
title: Show an empty page
epic: E001
status: todo
depends: []
spec: [MAP-010]
decisions: [D0005, D0007]
---

## Goal

The web client builds, and shows a page with the name Nothlir. Agents have one command each for lint, tests and build.

## Scope

- Change: `web/`, a new CI workflow in `.github/workflows/`
- Leave alone: languages, requests to the server and the look of the page

## Start here

- Use npm, so that Node.js is the only thing to install. Commit the lock file.
- Use the strict mode of TypeScript, Vitest for tests, and ESLint with `typescript-eslint`. In December 2026 `typescript-eslint` did not support
  TypeScript 7, so use the newest version that it supports.
- Test what the user sees with Testing Library, not the inside of components.
- "Nothlir" is a name and is not translated.

## Acceptance criteria

- [ ] The page shows the heading "Nothlir", and a test proves it.
- [ ] `npm --prefix web run dev` starts the page for development.
- [ ] The scripts `lint`, `test` and `build` exist, and `build` fails on a type error.
- [ ] MAP-010: the page tells phones to use the real width of the screen, and has no fixed widths.
- [ ] CI runs lint, tests and build on every pull request.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web test
npm --prefix web run build
go -C tools/work run . check
```
