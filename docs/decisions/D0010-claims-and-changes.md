---
id: D0010
title: Claims have a status and a version from the start
status: accepted
---

## Context

Conflicts and evidence come in M02, but names and sex are entered in E002. Adding a status to tables with data later is costly. Every change must also
be recorded (MAP-006), and must not silently replace a newer one (MAP-009).

## Decision

- Each claim is a row with its own ID, a status and a version. In M01 every claim is open, as in GEN-001. Each kind of claim has its own table.
- The version is a number that grows with each change. A command to change something carries the version that the user saw. If it is
  not the current one, the command is refused, and the answer has the current value.
- The version belongs to the claim and not to the person. So two windows can change two different names of one person.
- Before a change, the code locks the row of the person, so that rules about the whole person hold.
- Every change also writes a row in one table of changes: the tree, the user, the time, the command, what changed, and the value before as JSON.
  Both are saved together, or neither is. A context writes this row through a port.
- Every table of a tree has the tree in its key, and links between tables include it. So the database itself refuses a link to another tree (ONT-030).

## Alternatives

- **Simple columns for a name now, and claims in M02.** E002 is smaller. But M02 must then change the tables, the messages and the pages.
- **Store only the changes, and calculate the present from them (event sourcing).** History and sync are natural. But every read and every change of
  the model is harder.
- **One table for all kinds of claims, with JSON inside.** New kinds are easy. But the database can't check the links, and the queries for
  lists are slower.

## Consequences

- Undo, history and sync can use the table of changes, but none of them is built yet.
- No context sends domain events to another before one needs them.
