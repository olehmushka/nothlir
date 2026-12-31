# Instructions for agents

Nothlir is a genealogy application. The web version comes first, then the desktop version for Linux, then for
Windows. The backend is Go and holds the domain rules. The web client is TypeScript, and the desktop client is Qt with
Rust. The full process is in
[docs/process.md](docs/process.md). Read it when you write specs, plan work or are unsure which path a change takes.

## Do a task

1. Pick the task you were given, or one from `go -C tools/work run . next` that is not taken.
2. Run `go -C tools/work run . context <task id>`. It prints the task, the requirements and the
   decisions it depends on. Start from that, and open other files only when the work needs them.
3. Work on one branch for this task only. Name it after the task file, in lower case, such as
   `t0003-connect-the-database`. Push it before you write code, because the pushed branch shows that the task is taken.
4. Write a failing test for each acceptance criterion first, then the code.
5. Stay inside the task's scope. Put anything else you notice in the pull request under "Found on the way".
6. Run the commands under "Verify" in the task, and `go -C tools/work run . check`.
7. Tick the acceptance criteria you have proved, set `status: done`, and open one pull request.

## Stop and ask

Stop when the spec is silent, contradicts itself or looks wrong, or when the task can't be done
within its scope. Say what is unclear and propose an answer. Do not pick a behaviour silently, and do not
change a requirement or an acceptance criterion to match your code.

## Always

- Write the domain terms exactly as the spec does, in code, tests and documents.
- Keep the domain free of frameworks, storage, network and UI. It defines ports, and adapters implement them.
  In Go, `uber.fx` appears only where the application is wired together.
- Put the requirement ID in the name or a comment of the test that proves it, such as `GEN-001`.
- Never hard-code text that a user sees. It goes through translation, and layouts must work right to left.
- Never commit data about real people, in fixtures, examples or screenshots. Invent it. This repository is public.
- Before you add a dependency, check that its licence fits [D0004](docs/decisions/D0004-licence.md).
- Never skip, weaken or delete a test to make a change pass.
- Write documents, code comments and pull requests in simplified English: common words, short sentences, one idea in
  each. Use a term from the glossary when there is one.

## Keep this file short

Add a rule here only when an agent got something wrong without it. Rules for one directory go in an
`AGENTS.md` in that directory. Do not add a `CLAUDE.md` or `CLAUDE.local.md`,
because Claude Code then stops reading `AGENTS.md` files.
