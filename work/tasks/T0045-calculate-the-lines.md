---
id: T0045
title: Calculate the lines between the people
epic: E003
status: todo
depends: [T0044]
spec: [KIN-020, KIN-022, ONT-020, ONT-027]
decisions: [D0011]
---

## Goal

A plain function turns the places and the links into lines, so that it is clear who belongs to whom.

## Scope

- Change: `web/src/tree/`
- Leave alone: drawing, and different lines for adoptive, foster and step links, which come in E005

## Start here

- A couple has one line between the two cards. The line to their children starts in the middle of it. Each couple has its own number, and the page gives a colour to it.
- Partners who do not stand next to each other have a line that goes below the cards between them.
- A child with one known parent, or with parents who are no couple, has a line from the parents too. A child with birth and adoptive parents has one line for
  each pair.
- Two lines that go sideways between the same rows need different heights when they would lie on each other.
- One child can be linked to one parent in two ways, for example birth and genetic. This is still one line.

## Acceptance criteria

- [ ] ONT-027: there are five lines for couples, and each of the children has a line to the right couple.
- [ ] KIN-022: the lines of the children of Ann and Antony and those of Ann and David start at different couples.
- [ ] KIN-020: Nicole has a line to Chen and a line to her parents.
- [ ] ONT-020: a child with birth and adoptive parents has two lines. A child with one known parent has one.
- [ ] No line goes through a card in any of the example families.
- [ ] Lines of two different couples never lie on each other in any of the example families.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web run check:messages
npm --prefix web test
npm --prefix web run build
go -C tools/work run . check
```
