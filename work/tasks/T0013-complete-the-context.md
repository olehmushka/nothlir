---
id: T0013
title: Print the model and all binding rules in the context
epic: E001
status: done
depends: []
spec: []
decisions: [D0002]
---

## Goal

An agent gets the exact domain terms and every binding rule of a decision from the `context` command, without searching for them.

## Scope

- Change: `tools/work/`, and the "Decision" and "Consequences" sections in `docs/decisions/`
- Leave alone: the meaning of any decision, and all files in `spec/`

## Start here

- `context` in `tools/work/query.go` prints each requirement, but not the model of the file it comes from. Add the sections "Model" and
  "Commands and events" of that file.
- `spec/ontology.md` has no such sections. For its requirements, print "Things" and "Claims". A file may have none of the four, such as
  `spec/context-map.md`.
- `context` prints only the "Decision" section of a decision, and this stays so. Some rules that code must follow are under "Consequences", so move
  them: tests keep their examples as data (D0005), the domain does not depend on PostgreSQL (D0006), the tree view draws only what is
  visible, and one place sets both languages (D0007). Look for others in the same files.

## Acceptance criteria

- [x] For a task with a requirement from a bounded context, `context` prints the model, commands and events of that context.
- [x] For a task with a requirement from the ontology, `context` prints its things and claims.
- [x] Each section is printed once, also when several requirements come from the same file.
- [x] A file without these sections causes no error and no empty heading.
- [x] The output for T0004 has the rule that one place sets both languages, and the output for T0003 has the rule that the domain does not depend on PostgreSQL.
- [x] `check` gives no warning about the length of a context.

## Verify

```sh
go -C tools/work vet ./...
go -C tools/work test ./...
go -C tools/work run . check
```
