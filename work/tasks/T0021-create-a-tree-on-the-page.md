---
id: T0021
title: Create and open a tree on the page
epic: E002
status: todo
depends: [T0019, T0020]
spec: [TRE-009, MAP-009, MAP-010, MAP-011]
decisions: [D0007, D0009]
---

## Goal

The user sees their trees, creates one, opens it, and changes its name and languages.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: the server, and what is inside a tree. An open tree shows only its name and settings

## Start here

- Use `@tanstack/react-query` to read and refresh data from the server. Later pages follow the same way.
- `Intl.DisplayNames` gives the names of languages in the language of the interface, so they are not in our files.
- Take the list of languages from ISO 639-1. The languages of the interface are only a small part of it.
- Show names of trees with `NameText`.

## Acceptance criteria

- [ ] A user without trees sees an offer to create the first one.
- [ ] TRE-009: the form offers Ukrainian and English first, and the user can choose any language or no second one.
- [ ] A created tree is still in the list after the page is loaded again.
- [ ] MAP-009: when another window changed the tree first, the page shows the newer value and keeps what the user typed.
- [ ] When the server can't be reached, the page says so and keeps what the user typed.
- [ ] MAP-010, MAP-011: the new pages are in the browser tests for phone width and all three languages.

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
