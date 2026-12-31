---
id: T0016
title: Give findings a next step and correct the size limit
epic: E001
status: done
depends: [T0015]
spec: []
decisions: [D0002]
---

## Goal

Problems that an agent finds on the way are not lost, and the limit for the size of a task fits real tasks.

## Scope

- Change: `docs/process.md`, `.github/pull_request_template.md`
- Leave alone: `AGENTS.md` and `tools/work/`

## Start here

- Pull requests have the section "Found on the way", but the process does not say what happens to it after the merge.
- The limit of 200 changed lines excludes only generated files. T0001 added 405 lines, but only 191 without tests and `go.sum`, and it was not too large.
- Tests must not count, or the limit rewards an agent that writes fewer of them. The limit of 15 minutes for a review stays.

## Acceptance criteria

- [x] "Review" in `docs/process.md` says that before the merge, the owner decides for each finding: a new task, a spec change, or nothing.
- [x] The pull request template asks for a proposal for each finding.
- [x] The limit of 200 changed lines does not count tests and generated files.

## Verify

```sh
go -C tools/work vet ./...
go -C tools/work test ./...
go -C tools/work run . check
```
