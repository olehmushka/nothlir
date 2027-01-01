---
id: T0047
title: Move and zoom the tree
epic: E003
status: done
depends: [T0046]
spec: [KIN-025, KIN-026, MAP-007, MAP-010]
decisions: [D0011]
---

## Goal

The user moves and zooms the tree with a mouse, a wheel, fingers or the keyboard, and it stays smooth.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: opening more branches, which comes in E005

## Start here

- `d3-zoom` gives the transform. Write it to the page directly, and not through the state of React for each movement.
- A press that moves a little is still a press on a card. A longer movement is not.
- Buttons for "larger", "smaller" and "show everyone" are needed too, because not everyone has a wheel or two fingers.
- When a card gets the focus from the keyboard, the browser may scroll the page by itself and break the transform. Move the tree instead.
- Users can ask their system for less movement. Then the tree jumps and does not glide.

## Acceptance criteria

- [x] KIN-026: at the start, the person in the middle of the family is visible and large enough to read, also on a phone.
- [x] MAP-010: on a phone, one finger moves the tree, two fingers zoom it, and the page itself does not move or zoom.
- [x] With the keyboard only, every card can be reached, and the card with the focus is always visible.
- [x] "Show everyone" fits the whole tree into the window.
- [x] MAP-007, D0011: in a tree of 2,000 made-up people, a test shows that only the cards near the visible part are in the page.
- [x] KIN-025: all of this works in Hebrew too.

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
