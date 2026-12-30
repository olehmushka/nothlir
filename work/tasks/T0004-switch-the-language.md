---
id: T0004
title: Switch the page between English and Ukrainian
epic: E001
status: todo
depends: [T0002]
spec: [MAP-011]
decisions: [D0007]
---

## Goal

The user chooses the language of the page. Every later text has a place to go. Hebrew comes in the next task.

## Scope

- Change: `web/`
- Leave alone: right-to-left layout, which is T0005, and the check for missing translations, which is T0006

## Start here

- Keep one file for each language, such as `web/src/messages/en.json`. A key says where the text is used, such as `language.label`.
- One component sets the language for `react-intl`, for React Aria, and in `lang` on the `html` element.
- Keep the list of languages in one place, with the name of each language in that language: "English", "Українська". More languages come later.
- A browser can ask for `uk-UA`. That means Ukrainian.
- The page needs one short text besides the name, to prove that the language changes.

## Acceptance criteria

- [ ] MAP-011: the first visit uses the language of the browser, and English when we do not have that language.
- [ ] MAP-011: the user changes the language, and the text and `lang` change without loading the page again.
- [ ] MAP-011: after the page is opened again, the chosen language is still used.
- [ ] A saved language that we do not have does not break the page. It is treated as a first visit.
- [ ] The control works with only the keyboard.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web test
npm --prefix web run build
go -C tools/work run . check
```
