---
id: T0011
title: Invent a tree of any size
epic: E001
status: done
depends: [T0001]
spec: [ONT-020, ONT-022, ONT-023, ONT-027]
decisions: [D0005]
---

## Goal

One command makes an invented tree with as many people as asked. Tests of speed use it, because real data is never allowed.

## Scope

- Change: `server/internal/invent/`, `server/cmd/invent/`
- Leave alone: the database, and types for the real domain. They come in E002 and E003

## Start here

- The command is `go -C server run ./cmd/invent -people 1000 -seed 1`. It writes one JSON object on each line: a person, a parentage or a
  union, each with its type.
- Go code in T0012 uses the package directly. So the package gives the objects one by one, and the command only prints them.
- Make people generation by generation, about 25 generations for a million people. Then nobody can be their own ancestor.
- Let people marry inside a small group of neighbours. Then lines join again after some generations, as in a real village, which is the hard case for reading.
- Take names from a short invented list, each in Ukrainian and in English.
- Do not keep the whole tree in memory. Only the last generations are needed.

## Acceptance criteria

- [x] The same size and seed always give the same tree. Another seed gives another tree.
- [x] The tree has exactly the number of people asked for, also for 1 and for 0.
- [x] ONT-022: nobody is their own ancestor.
- [x] ONT-023: two people have at most one union.
- [x] ONT-027: a tree of 10,000 people has at least one pair of families that is joined by two unions, and people with more than one union.
- [x] One million people are made in under one minute, with less than 500 MB of memory. The pull request shows the numbers.

## Verify

```sh
go -C server vet ./...
go -C server test ./...
go -C server run ./cmd/invent -people 1000000 -seed 1 > /dev/null
go -C tools/work run . check
```
