---
id: T0014
title: Check that tasks and tests name their requirements
epic: E001
status: todo
depends: [T0013]
spec: []
decisions: [D0002]
---

## Goal

`check` finds a requirement that a task uses but does not list, and a finished task whose requirement has no test.

## Scope

- Change: `tools/work/`
- Leave alone: tasks and tests, unless a new check finds a mistake in them

## Start here

- T0012 once used a requirement in its criteria that was not in its `spec` field, so `context` did not print it.
- Look for requirement IDs in the whole text of a task, but only for tasks that are `todo`. Old tasks are history.
- For a task that is `done`, each ID in `spec` must be in at least one test file. Test files end with `_test.go`, `.test.ts`, `.test.tsx` or `.spec.ts`.
- Do not count the tests of `tools/work/` itself, because they use IDs as examples. Skip the same folders as `walkMarkdown`.
- This proves only that a test names the requirement. The reviewer still checks that the test is good.

## Acceptance criteria

- [ ] `check` fails when the text of a `todo` task names a requirement that is not in its `spec`. The error names the task and the ID.
- [ ] `check` fails when a `done` task lists a requirement that no test file names. The error names the task and the ID.
- [ ] A retired requirement of a `done` task needs no test.
- [ ] An ID in `node_modules` or in the tests of `tools/work/` does not count as a test.
- [ ] `check` passes on this repository.

## Verify

```sh
go -C tools/work vet ./...
go -C tools/work test ./...
go -C tools/work run . check
```
