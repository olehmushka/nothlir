---
id: T0048
title: Show the chosen person next to the tree
epic: E003
status: done
depends: [T0040, T0047]
spec: [KIN-004, KIN-027, MAP-009, MAP-010]
decisions: [D0007]
---

## Goal

A press on a card opens a panel with the names and relatives of the person, and the tree stays visible.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: adding people (T0049) and changing links (T0051)

## Start here

- The page of a person already shows and changes the names and the sex. Show the same parts in the panel, and do not build them again.
- The chosen person is in the address too, next to the one in the middle. A press on a card does not move the middle. The old address of a person opens the tree around
  them with the panel open, so the page of the person is not needed any more. The list of people uses this address.
- The relatives are in groups: parents, partners, children, brothers and sisters. The kind of a link is shown when it is not birth.
- On a phone, the panel covers the lower part. The chosen card must not be under it, so move the tree when the panel opens.
- Half-typed changes must not be lost without a question when the user presses another card.

## Acceptance criteria

- [x] KIN-027: a press on Ann shows her names, parents, both partners, children and Chen as her brother. The tree stays visible.
- [x] KIN-027: a press on a relative in the panel chooses them. "Show the tree around this person" puts them in the middle.
- [x] The user can also make this person the first one of the tree.
- [x] KIN-004: a half-brother is marked, and so is a brother for whom a parent is not known.
- [x] MAP-010: on a phone 360 pixels wide, the panel covers the lower part, can be closed, and the chosen card is visible above it.
- [x] The key Escape closes the panel, and the focus returns to the card.
- [x] MAP-009: changing a name in the panel still works as before, also with a newer value from another window.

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
