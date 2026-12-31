# Development process

The project owner decides what to build and approves it. AI agents write specs, tasks, code and tests. Everything an
agent needs is a file in this repository, so any agent can continue the work of another.

## The path of a change

| Step | Output | Approved when |
| :-- | :-- | :-- |
| 1. Specify | Requirements with IDs in `spec/` | The owner merges the spec pull request |
| 2. Plan | A milestone, its epics, and tasks for the next epic | The owner merges the planning pull request |
| 3. Build | One task, as one pull request with code and tests | Checks pass, a second agent has reviewed it, and the owner merges |
| 4. Learn | A fix to a spec, template or rule | Same as step 1 |

A file on `main` is approved. There is no separate approval field to maintain.

Specify and split only what comes next. A spec or task written months early is usually wrong by the time
it is used.

## Choose the lightest path that fits

| Change | What it needs |
| :-- | :-- |
| Typo, formatting, dependency update, refactoring with no change in behaviour | A pull request |
| Bug, where the spec is right and the code is wrong | A failing test and the fix, in one pull request |
| Bug, where the spec is wrong or silent | A spec change first, then the fix |
| New or changed behaviour | Requirement, then task, then code |
| A choice that is costly to reverse, such as a storage engine or file format | A decision record first |

## Language

Specs, code and other documents are in simplified English:

- Use common words and short sentences, with one idea in each sentence.
- Use one word for one thing. `spec/glossary.md` gives each domain term in English, Ukrainian and Hebrew.
- Explain a technical word the first time, or link to its explanation.

## Spec

The spec says what the product does and what its words mean. It does not say how the code does it. The
format is in [spec/README.md](../spec/README.md).

The spec describes the product as it should be now. Change it in place; Git keeps the history. When code
and spec disagree, neither wins by default: the owner decides which one is wrong.

A small clarification that changes no behaviour can go in the task's own pull request. Mark it in the
description.

## Milestones, epics and tasks

- A **milestone** is a version someone can use for something real.
- An **epic** is one capability inside a milestone.
- A **task** is one pull request.

The format is in [work/README.md](../work/README.md).

### A task is the right size when

- The owner needs 15 minutes at most to review the pull request. Smaller is better: a small task is easier to
  review, and an agent reads less to do it. Over 200 changed lines, without tests and generated files, is a sign to
  split. `go.sum` is a generated file. Tests do not count, because the limit must not reward fewer tests.
- It changes one thing, and `main` works after it is merged.
- An agent with no memory of the project can do it from the output of the `context` command.
- Its acceptance criteria can be proved by a test or a command.

Prefer a thin slice through all layers over one layer at a time. Split by behaviour first, and by layer only
when a slice is still too large.

### Minimal but complete context

A task **links** to requirements and decisions by ID and never copies them, because copies go stale. It
**states** only what no other file says: the goal, the limits, where to start in the code, and known traps.
The `context` command joins these into one text. The `check` command warns when that text passes 300 lines.
Split the task then.

## Build

One agent works on one task, on one branch, in a fresh session. Tasks that `next` lists together can run in
parallel, if they do not change the same files. The pushed branch shows that a task is in progress, so no
file records it. The branch is named after the task file, in lower case, and the agent pushes it before it writes
code. `next` marks a task that has a branch as taken. A branch can be left behind, so look at it before you decide
that nobody works on the task.

Acceptance criteria are fixed once the task is on `main`. If one is wrong, change it in a separate pull request.

## Review

1. **Checks.** CI runs the tests and the `check` command.
2. **Second agent.** A fresh session, from another vendor when possible, gets the `context` output and the diff,
   but not the author's reasoning. It looks for unmet criteria, behaviour the spec does not mention, and tests that
   would pass even if the code were wrong.
3. **The owner** reads the pull request description, the tests and the risky parts, and merges.

The section "Found on the way" in the pull request lists problems outside the task's scope. The author proposes a next
step for each finding. Before the merge, the owner decides for each finding: a new task, a spec change, or nothing.

## Improve the process

When an agent makes the same mistake twice, fix the cause: first with a test or a check, then with a
template, and only last with a new rule in `AGENTS.md`. After each milestone, delete rules and steps that
did not help.

## Definition of done

- Each acceptance criterion is ticked and has a test or command that proves it.
- The tests and `check` pass.
- The spec still describes what the product does.
- New text for users is translatable.
- The task's status is `done` in the same pull request.
