---
id: T0028
title: Show a person on the page
epic: E002
status: todo
depends: [T0021, T0023]
spec: [ONT-040, GEN-019, MAP-010, MAP-011, MAP-012]
decisions: [D0007, D0009]
---

## Goal

A person has a page with their own address. It shows all names in all forms, and the sex.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: forms that add or change something

## Start here

- The heading is the main name in the main language of the tree, with the second language next to it. The server says which name is the main one.
- Show each form with its language. `NameText` keeps the direction of a name, but also set the `lang` attribute, so that a screen reader reads it well.
- Until the form of T0029 exists, the browser tests can add a person with a request to the server.

## Acceptance criteria

- [ ] ONT-040: the heading shows the Ukrainian and the English form together. When a language has no form, the original is shown, and never twice.
- [ ] All names are shown with their types and all their forms.
- [ ] GEN-019: a person without a sex or without a name has a text in the language of the user, such as "Name unknown".
- [ ] MAP-012: in Hebrew, the page goes from right to left, and "Olena Koval" keeps its direction.
- [ ] MAP-010, MAP-011: the page is in the browser tests for phone width and all three languages.
- [ ] An unknown person or tree shows the "page not found" page.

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
