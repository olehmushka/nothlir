---
id: E004
title: Record births, deaths, marriages and divorces
milestone: M01
status: todo
---

## Goal

The user can say when things happened, also when the date is not exact or comes from another calendar.

## Done when

- [ ] The user adds a birth, death, burial, cremation, marriage, separation, divorce and annulment.
- [ ] Dates such as "about 1901", "March 1880" and a Julian or Hebrew date keep their words and sort correctly.
- [ ] After a divorce the union is shown as divorced, and after a new marriage of the same couple as current.
- [ ] In the tree, an ended union looks different from a current one (KIN-022), and an ended one is not suggested for a new child (GEN-024).
- [ ] Each person is shown as living, dead, probably dead or unknown.

## Requirements

- Events and dates: ONT-025, ONT-042
- Calculated from events: GEN-013, GEN-014, GEN-016

## Before it starts

- Specify how the user says that a person is living (GEN-016). No claim or command holds it. Proposal: an absence of death.
- Specify when a person is shown as living. GEN-016 does not say it. Proposal: born 110 years ago or less without a death, burial or cremation, or
  when the user says so.
- Specify the state of a union without events (GEN-013). Proposal: current, unless a partner is dead.

## Not included

- Where an event happened, and all other event types. They come in M02.
