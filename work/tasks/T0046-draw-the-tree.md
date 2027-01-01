---
id: T0046
title: Draw the tree
epic: E003
status: done
depends: [T0043, T0045]
spec: [KIN-020, KIN-022, KIN-024, KIN-025, KIN-026, ONT-027, MAP-012, MAP-013]
decisions: [D0007, D0011]
---

## Goal

The page of the tree shows everyone from the answer of the server as cards with lines.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: moving and zooming (T0047). Until then the page can be scrolled. The panel comes in T0048

## Start here

- A card has the name in the main language, and under it the name in the second language. Later the years come there, so leave a line for them only when E004 needs it.
- A card without a name says so. The sex is shown by more than a colour, because some people do not see the difference.
- The colours of couples need a light and a dark value in the theme. Six are enough, and then they repeat. The test of the theme must check them too.
- The label of each row names the generation, such as "Parents", "Brothers, sisters and partners" or "Grandchildren". More distant rows have a neutral name with a number.
- Each card is a button, and its order for the keyboard goes row by row. A screen reader can't see the lines, so the panel in T0048 tells it who is related.

## Acceptance criteria

- [x] KIN-020, ONT-027: a browser test sees the nine people of the family, each one once.
- [x] KIN-022: both partners of Ann are next to her.
- [x] KIN-024: each card has both names when both exist. Without a second language, it has one.
- [x] KIN-025, MAP-012: in Hebrew, the picture goes from right to left and an English name keeps its direction.
- [x] A very long name does not make the card larger, and the whole name can still be read by a screen reader.
- [x] MAP-013: cards, lines and labels are easy to see in both themes.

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
