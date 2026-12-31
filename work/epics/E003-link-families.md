---
id: E003
title: Link parents, children and partners
milestone: M01
status: todo
---

## Goal

The user can build a family of any shape. Family sites often fail here, so the family in ONT-027 is the main test.

## Done when

- [ ] The user adds a parent, child, partner, brother, sister or a person with another link in one step from a person.
- [ ] The family in ONT-027 can be entered, with two unions for Ann.
- [ ] A person can have birth and adoptive parents at the same time.
- [ ] Making a person their own ancestor is refused, with the reason.
- [ ] Before a delete, the user sees which links will be lost. A restored person has the same links.

## Requirements

- Links: ONT-020, ONT-022, ONT-023, ONT-024, ONT-027, ONT-031
- Editing: GEN-010, GEN-011, GEN-012, GEN-017, GEN-018

## Before it starts

- Specify what happens when the user adds a third birth parent. ONT-021 calls it a conflict, but conflicts come in M02. Proposal: refuse
  it in M01, with the reason.
- Specify what happens when the user adds a second union for the same two people (ONT-023). Proposal: refuse it, and show the union that exists.
- Specify if the application makes a patronymic from the name of the father (GEN-040). Proposal: not in M01, because each language needs its own
  rules.
