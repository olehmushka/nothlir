---
id: T0015
title: Show which tasks are taken
epic: E001
status: todo
depends: [T0014]
spec: []
decisions: [D0002]
---

## Goal

Agents that work in parallel do not start the same task. The branch on GitHub shows that a task is taken.

## Scope

- Change: `tools/work/`, `AGENTS.md`, `docs/process.md`, `work/README.md`
- Leave alone: the `status` field. It gets no new value

## Start here

- The branch of a task is named after its file, in lower case, such as `t0003-connect-the-database`. The agent pushes it before it starts to write code.
- `next` reads the names with `git ls-remote --heads origin`, so it needs no GitHub tool and no earlier `git fetch`.
- The documents now say that an open pull request shows that a task is in progress. Change this to the pushed branch in all of them.
- Tests use a Git repository in a temporary folder as `origin`, and never the network.
- A branch can be left behind. So `next` still lists a taken task, with the name of its branch, and the reader decides.

## Acceptance criteria

- [ ] `next` marks a task as taken when `origin` has a branch that starts with its ID and a hyphen, and shows the name of the branch.
- [ ] A branch such as `t00031-other` does not mark T0003.
- [ ] When `origin` can't be read, `next` still lists the tasks, and says that it does not know which are taken.
- [ ] `AGENTS.md` says how to name the branch and when to push it.
- [ ] `AGENTS.md`, `docs/process.md` and `work/README.md` say the same about work in progress.

## Verify

```sh
go -C tools/work vet ./...
go -C tools/work test ./...
go -C tools/work run . check
```
