---
id: E001
title: Run an empty application in three languages
milestone: M01
status: todo
---

## Goal

Every later task needs a working application to add to: one page, one server and one database, with tests. Languages
and the size of the data are hard to add later, so they are proved here.

## Done when

- [ ] One command starts the application on a new Linux computer, and the page opens in a browser.
- [ ] The user changes the language between English, Ukrainian and Hebrew, and the Hebrew page goes from right to left.
- [ ] The page fits a phone screen, so that later pages start from a layout that does.
- [ ] A check fails when a text for users is not translated.
- [ ] One command makes an invented tree of any size, and the chosen storage reads four generations from one million
  people in under one second.
- [ ] CI runs all tests on every pull request.

## Requirements

None. This epic has no behaviour of its own.

## Before it starts

- Decide the database and the TypeScript framework, each in a decision record. The rest is in
  [D0005](../../docs/decisions/D0005-web-version.md).
