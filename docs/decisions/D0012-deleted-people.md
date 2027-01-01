---
id: D0012
title: A deleted person stays in the tables with a mark
status: accepted
---

## Context

A deleted person can be restored at any time, and their links come back, also when the other person is restored much later (GEN-026).
So the person, their claims and their links must be kept somewhere.

## Decision

- Deleting a person writes the time of deletion in the row of the person. Their names, sex, parentages and unions stay as they are.
- A link counts only when both of its people are not deleted. So nothing has to be written in the link, and it comes back by itself.
- Each context reads people and links through views of the database that leave out the deleted ones. Only the list of deleted people and the restore
  read the tables directly.
- Before a person is restored, each link that would come back is checked against the rules, such as ONT-022. A link that breaks a rule is deleted for
  good, and the answer names it.
- A link or a name that the user deletes alone is deleted for good, as before. The table of changes keeps its value.

## Alternatives

- **Move deleted people to other tables.** Reading the normal tables stays simple. But links between two deleted people are hard to keep, and each
  new kind of claim needs a second table.
- **Delete the rows, and restore from the table of changes.** There is only one place for old values. But an old record has the form of its time, so each
  change of the model must also be able to read all older forms.

## Consequences

- A query that forgets the views shows deleted people. A test must search the code for direct reads of the tables.
- Nothing is ever removed for good in this way. Before other people can use a tree (M05), there must be a way to do that.
