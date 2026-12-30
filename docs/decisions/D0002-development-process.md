---
id: D0002
title: Spec-driven development with plain files in the repository
status: proposed
---

## Context

AI agents implement the product, and no single vendor may be required. Work must be tracked inside the
repository. Agents start each session without memory, so tasks must be small and carry their context.

Two studies shaped the details:

- [Evaluating AGENTS.md](https://arxiv.org/abs/2602.11988) found that instruction files raise cost by over 20% on
  average and do not generally raise success. Agents do follow the instructions, and repository overviews do not help.
- [Spec-Driven Development as Prescribed and as Practiced](https://arxiv.org/pdf/2608.25202) found that specs go
  stale, that review becomes the bottleneck, and that people skip specs for small changes.

## Decision

- Use the process in [docs/process.md](../process.md).
- `AGENTS.md` is the only instructions file, and it stays short.
- Requirements have stable IDs. Tasks and tests refer to them.
- A small Go tool checks the links and prints the context for a task.

These points are defaults that the owner has not confirmed yet:

- The owner approves every spec and every pull request.
- One task is one pull request that takes about 15 minutes to review.
- Specs and code are in English, with a glossary in English, Ukrainian and Hebrew.

## Alternatives

- **GitHub Spec Kit, OpenSpec or a similar kit.** They bring their own commands and folders for each change. Our
  long-lived domain model needs a different shape.
- **Backlog.md.** It is a good task board, but it does not know about our requirements, and it needs a separate
  installation. It can still be adopted later, because tasks are already Markdown files.
- **GitHub Issues.** They are outside the repository.

## Consequences

- We maintain a tool of a few hundred lines of Go.
- Claude Code must be version 2.1.281 or later to read `AGENTS.md` reliably.
