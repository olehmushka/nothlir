---
id: D0006
title: PostgreSQL as the database of the server
status: accepted
---

## Context

The server keeps linked data: people, parentages and claims. Trees are designed for a million people (MAP-007). Relatives
join in M05, and search must find names in other spellings (SEA-003).

We measured with one million invented people in 25 generations, on a computer with 4 processors. Times are the middle and the
slowest of 200 people, or of 50 for the last row. The database was warm, so its data was already in memory.

| Read | PostgreSQL 16 | SQLite 3.55 |
| :-- | :-- | :-- |
| Four generations of ancestors | 0.5 ms, 5.2 ms | 0.2 ms, 1.4 ms |
| Four generations of descendants | 1.1 ms, 4.0 ms | 0.2 ms, 0.4 ms |
| Twenty generations of ancestors | 13 ms, 36 ms | 12 ms, 27 ms |

Both are far below the limit of one second, so speed did not decide.

## Decision

The server uses PostgreSQL 18 or later. Go code uses it through `pgx`, with SQL written by hand and only in
adapters. `goose` applies migrations, which are SQL files in the repository. Generations are read with recursive queries.

The domain must not depend on PostgreSQL.

## Alternatives

- **SQLite.** It needs no installation, and was slightly faster. But only one write runs at a time, and search in
  other spellings and backups while the server runs need more of our own work.
- **A graph database, such as Neo4j.** Paths between people are natural in it. But it adds one more query language, and our reads
  are already fast.

## Consequences

- A new computer needs Docker or Podman, or an installed PostgreSQL.
- The desktop application needs another storage engine, which is chosen before M06.
