---
id: T0006
title: Fail when a text is not translated
epic: E001
status: done
depends: [T0005]
spec: [MAP-011]
decisions: [D0007]
---

## Goal

CI stops a pull request that adds a text for users in only one language, or writes it directly in the code.

## Scope

- Change: `web/`, the CI workflow of the web client
- Leave alone: the texts that exist, unless the new check finds a mistake in them

## Start here

- `formatjs verify` from `@formatjs/cli` compares the language files. The options `--missing-keys`, `--extra-keys` and
  `--structural-equality` cover the first three criteria.
- The rule `formatjs/no-literal-string-in-jsx` from `eslint-plugin-formatjs` finds text in the code, also in attributes such as `title`.
- The name "Nothlir" must stay allowed.
- Prove each criterion with a broken example in a test, so that the check itself can't stop working silently.

## Acceptance criteria

- [x] The check fails when a key is missing in one language.
- [x] The check fails when a language has a key that English does not have.
- [x] The check fails when a translation loses a variable, such as `{count}`.
- [x] Lint fails when a component contains text for users that does not come from the language files.
- [x] CI runs these checks on every pull request.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web test
npm --prefix web run build
npm --prefix web run check:messages
go -C tools/work run . check
```
