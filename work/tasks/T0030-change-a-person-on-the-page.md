---
id: T0030
title: Change a person on the page
epic: E002
status: done
depends: [T0025, T0029]
spec: [ONT-040, GEN-015, GEN-041, GEN-042, MAP-009, MAP-010]
decisions: [D0007, D0009, D0010]
---

## Goal

On the page of a person, the user adds, changes and deletes names, chooses the main name, and changes the sex.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: the server, and a page for the history of changes

## Start here

- Use the fields of a name from T0029, and the way T0021 shows a newer value from another window.
- After a refused save, the user decides: keep the newer value, or save their own on top of it. The second one sends the new version.

## Acceptance criteria

- [x] GEN-041: the user adds a married name and a religious name, each with its forms.
- [x] ONT-040, GEN-042: the user adds a second form in the same language, removes a form, and chooses the original.
- [x] GEN-015: the user chooses the main name, and the heading changes at once.
- [x] Before a name is deleted, the page asks. The question names it.
- [x] MAP-009: in a browser test, two windows change the same name. The second save is refused, and the page shows the newer value next to what the
  user typed.
- [x] MAP-010: every action works at phone width by touch.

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
