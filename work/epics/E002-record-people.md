---
id: E002
title: Record people with names in several languages
milestone: M01
status: done
---

## Goal

The user can create a tree and keep a list of people in it. A person is the centre of everything else.

## Done when

- [x] The user creates a tree, adds people, and finds them again after a restart.
- [x] A name has a Ukrainian and an English form. A person has birth, married and religious names, and the user chooses the main one.
- [x] The sex of a person is entered, or left out.
- [x] In an invented tree of one million people, a person and the first part of the list each open in under one second.
- [x] When two windows change the same name, the second save is refused and shows the newer value.
- [x] Each change is recorded with its user, its time and the value before.

## Requirements

- Trees: TRE-001, TRE-008, TRE-009, ONT-030, MAP-003
- Names and sex: ONT-040, ONT-041, ONT-045, GEN-015, GEN-019, GEN-040, GEN-041, GEN-042
- List: GEN-050, GEN-051
- Data: MAP-001, MAP-002, MAP-006, MAP-009
- Page: MAP-013

The speed tests also use MAP-007, which is planned in E005.

## Not included

- Undo of any change, and a page that shows the history. Only the record is kept.
- Relatives. The form for a new person asks for them in E003.
- Deleting a person. It comes in E003, together with restoring. Deleting a tree comes in M03.
- Nicknames and other types of names. They come in M02.
