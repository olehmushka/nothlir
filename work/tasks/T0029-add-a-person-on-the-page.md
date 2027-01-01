---
id: T0029
title: Add a person on the page
epic: E002
status: done
depends: [T0028]
spec: [ONT-041, ONT-045, GEN-019, GEN-040, GEN-041, TRE-009, MAP-010, MAP-011]
decisions: [D0007, D0009]
---

## Goal

The user adds a person with a name in two languages and their sex, quickly and only with the keyboard if they want.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: the server. The relation to another person comes in E003, so leave a place for it at the top of the form

## Start here

- Each form of a name has a given name, a surname and a full name. The full name follows the other two until the user changes it by hand.
- The first form with text is the original, and the user can choose another one.
- Do not send a language where the user typed nothing.
- Build the fields of one name as a separate part, because T0030 uses them again.

## Acceptance criteria

- [x] TRE-009, ONT-045: the form has fields for the main and the second language, and the user can add a form in any other language.
- [x] GEN-040: the full name is made while the user types, can be corrected, and then stays as it is.
- [x] GEN-041: the label says that the surname is the one at birth, in all three languages (MAP-011).
- [x] GEN-019: the sex can be left out. ONT-041: nothing fills in a surname by itself.
- [x] After saving, the page of the person opens. A second press while saving does not add the person twice.
- [x] When saving fails, the page says so and keeps what the user typed.
- [x] MAP-010: the form is in the browser test for phone width.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web run check:messages
npm --prefix web test
npm --prefix web run build
docker compose up --build --detach --wait
npm --prefix e2e ci
npm --prefix e2e test
docker compose down
go -C tools/work run . check
```
