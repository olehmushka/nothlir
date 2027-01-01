---
id: T0049
title: Add a relative from the tree
epic: E003
status: done
depends: [T0038, T0048]
spec: [ONT-027, GEN-010, GEN-011, GEN-018, GEN-024, KIN-028, MAP-010, MAP-011]
decisions: [D0007, D0009]
---

## Goal

The user adds a new parent, partner, child, brother or sister from the tree, in one short form.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: people who are already in the tree (T0050)

## Start here

- The chosen card has three buttons "+": above for a parent, at the side for a partner, and below for a child. The panel has one button for all kinds of relatives.
- The form is the one for a new person from E002, with the relation at its top: father, mother, son, daughter, brother, sister, or partner.
- For a child, the form asks for the other parent. For a brother or sister, it asks for the shared parents. For a parent or a child, it asks for the kind of the link.
- No union has ended yet, because events come in E004. So the partner who was added last is suggested.
- The link "No relation" stays possible on the page with the list of people. The answer of the server can refuse a link. Each reason needs its own text.

## Acceptance criteria

- [x] KIN-028: after saving, the new person is in the tree and is chosen. The person from whom the form was opened stays in the same
  place of the window.
- [x] GEN-018: "daughter" fills in the sex, and the user can change it.
- [x] GEN-024: for a child of Ann, David is suggested. With "not known", the child is linked only to Ann.
- [x] GEN-011: the user can choose one shared parent only.
- [x] GEN-010: the family in ONT-027 can be entered without leaving the tree, except for one link between two people who are already there.
- [x] When the server refuses the link, the page gives the reason in the three languages (MAP-011) and keeps what the user typed.
- [x] MAP-010: the form works by touch on a phone 360 pixels wide, and a second press does not add the person twice.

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
