---
id: E003
title: Link parents, children and partners
milestone: M01
status: todo
---

## Goal

The user can build a family of any shape and sees it as a simple tree. Family sites often fail here, so the family in ONT-027 is the main test.

## Done when

- [ ] Opening a tree shows a simple tree view, with a panel for the chosen person. The list of people is a second page.
- [ ] The user adds a parent, child, partner, brother or sister in one step from a person in the tree.
- [ ] The family in ONT-027 can be entered, with two unions for Ann, and its nine people are drawn, each one once.
- [ ] A person can have birth and adoptive parents at the same time.
- [ ] Making a person their own ancestor is refused, with the reason. So are a third birth parent and a second union of the same couple.
- [ ] Before a delete, the user sees which links will be lost. A restored person has the same links.
- [ ] All of this works in the browser of a phone, and in Hebrew from right to left.

## Requirements

- Links: ONT-020, ONT-022, ONT-023, ONT-024, ONT-027, ONT-031
- Editing: GEN-010, GEN-011, GEN-012, GEN-017, GEN-018, GEN-024, GEN-025, GEN-026
- Tree: KIN-020, KIN-022, KIN-024, KIN-025, KIN-026, KIN-027, KIN-028, KIN-029

## Limits

- The simple tree shows everyone within three links of the centre person, where a link goes to a parent, a child or a partner.
  To see more, the user shows the tree around another person. Opening branches comes in E005.
- A third birth parent is refused, as ONT-021 says for the time before M02.
- Events come in E004, so nothing can say yet that a union has ended. Until then all unions look the same (KIN-022), and the partner
  added last is suggested as the other parent (GEN-024).

## Look

The [mockup](https://claude.ai/artifact/CeW4Fs37NW3FwC8jGxqC5M) shows the layout that the owner approved. It is private to the owner, so each
task for a page describes what it needs. Where the mockup and the spec differ, the spec is right.

## Decided before it started

- How the tree is drawn: [D0011](../../docs/decisions/D0011-tree-drawing.md).

## Not included

- Other links, such as friend or neighbour. They come in M02 with the other kinds of claims.
- A patronymic made from the name of the father.
- Different lines for adoptive, foster and step links, and the view of ancestors. They come in E005.
