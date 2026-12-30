---
id: T0005
title: Add Hebrew with right-to-left layout
epic: E001
status: todo
depends: [T0004]
spec: [MAP-011, MAP-012]
decisions: [D0007]
---

## Goal

The page works in Hebrew from right to left, and a check stops styles that work in only one direction.

## Scope

- Change: `web/`
- Leave alone: the check for missing translations, which is T0006

## Start here

- Set `dir` on the `html` element in the same component that sets `lang`.
- Write styles with `start` and `end` instead of `left` and `right`, such as `margin-inline-start`. Stylelint can refuse the others with
  its own rules `property-disallowed-list` and `declaration-property-value-disallowed-list`, so no plugin is needed.
- A name in another language needs its own direction. The `bdi` element does this.
- Say in the pull request that a fluent speaker has not checked the Hebrew texts.

## Acceptance criteria

- [ ] MAP-011: the user can choose "עברית", and all texts are in Hebrew.
- [ ] MAP-012: `dir` is `rtl` in Hebrew and `ltr` in English and Ukrainian, also after a change of language.
- [ ] MAP-012: there is one component for showing a name from the data, and a test proves that it keeps the direction of the name.
- [ ] `npm --prefix web run lint` fails on a style such as `margin-left` or `text-align: right`.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web test
npm --prefix web run build
go -C tools/work run . check
```
