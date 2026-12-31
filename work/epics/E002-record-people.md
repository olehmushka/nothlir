---
id: E002
title: Record people with names in several languages
milestone: M01
status: todo
---

## Goal

The user can create a tree and keep a list of people in it. A person is the centre of everything else.

## Done when

- [ ] The user creates a tree, adds people, and finds them again after a restart.
- [ ] A name has a Ukrainian and an English form, and the user chooses the main name.
- [ ] When two windows change the same name, the second save is refused and shows the newer value.
- [ ] Each change is recorded with its user, its time and the value before.

## Requirements

- Trees: TRE-001, ONT-030, MAP-003
- Names: ONT-040, ONT-041, ONT-045, GEN-015
- Data: MAP-001, MAP-002, MAP-006, MAP-009

## Before it starts

- Decide how the server and the web client describe their messages, so that a mismatch is found before the code runs.
- Decide if a name is stored as a full claim with a status from the start, although conflicts come in M02. Proposal: yes, because changing the
  tables later is costly.
- Specify which user owns the tree and is recorded with a change (TRE-001, MAP-006), because sign-in comes in M05. Proposal: one fixed local user.

## Not included

- Undo of any change, and a page that shows the history. Only the record is kept.
