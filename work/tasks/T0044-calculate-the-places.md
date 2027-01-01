---
id: T0044
title: Calculate the places of the people
epic: E003
status: todo
depends: [T0039]
spec: [KIN-020, KIN-022, KIN-025, KIN-029, ONT-027]
decisions: [D0011]
---

## Goal

A plain function turns the answer of the server into a place for each card.

## Scope

- Change: `web/src/tree/` (new)
- Leave alone: lines (T0045) and everything that draws

## Start here

- The mockup puts people first in simple rows. Then it moves each person many times a little towards the middle of their parents and children, and pushes apart those who
  are too near. This is enough for a small view, and you may choose a better way.
- Partners stand next to each other. With two partners, the person is between them. With three or more, this is not possible for all.
- The same answer must always give the same places. So do not use random numbers, and do not depend on the order in which the server sends people.
- A card is 172 pixels wide and 78 high in the mockup, and rows are 184 pixels apart. Pass these sizes to the function.
- Keep the examples as data, one file for each family, because T0045 uses them again.

## Acceptance criteria

- [ ] KIN-020, ONT-027: the nine people have nine places. No two cards touch.
- [ ] KIN-029: everyone of one generation has the same height, and a higher generation is higher on the page.
- [ ] KIN-022: Ann stands between Antony and David.
- [ ] Brothers and sisters without partners stand next to each other. Parents with one child stand with the middle of the two above the child.
- [ ] KIN-025: for a language from right to left, the picture is the exact mirror.
- [ ] When a child is added to Ann and David, everyone in the same row keeps their order.
- [ ] With 300 people from a made-up family where relatives marry, no cards touch and the function takes less than 100 milliseconds.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web run check:messages
npm --prefix web test
npm --prefix web run build
go -C tools/work run . check
```
