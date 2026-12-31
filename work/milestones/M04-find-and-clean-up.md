---
id: M04
title: Find people, relations and mistakes
status: todo
---

## Goal

The owner can work with a tree of thousands of people: find anyone, see how two people are related, and correct
duplicates and mistakes.

## Done when

- [ ] The owner searches "Koval" and finds a person whose name is written only as "Коваль".
- [ ] Ann and Nicole from ONT-027 are compared, and both relations are named in English, Ukrainian and Hebrew.
- [ ] The owner merges two duplicate people, and undoes it.
- [ ] The owner sees a list of unlikely facts, and dismisses one.

## Requirements

- Search: SEA-001, SEA-002, SEA-003, SEA-004, SEA-005, SEA-006, SEA-007, SEA-008, SEA-009, MAP-005
- Relations: KIN-001, KIN-002, KIN-003, KIN-004, KIN-005, KIN-006, KIN-007, KIN-008
- Duplicates: ONT-026, GEN-020, GEN-021, GEN-022, GEN-023, PLC-006, PLC-007, SRC-005
- Warnings: ONT-006, GEN-030, GEN-031, GEN-032

## Before it starts

- Correct when two paths are different in KIN-001. Ann reaches her brother Chen through both Alice and Bob, so the rule gives more relations than the two in its
  example. Proposal: paths through both parents of full siblings count as one.
