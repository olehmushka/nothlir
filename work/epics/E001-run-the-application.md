---
id: E001
title: Run an empty application in three languages
milestone: M01
status: done
---

## Goal

Every later task needs a working application to add to: one page, one server and one database, with tests. Languages
and the size of the data are hard to add later, so they are proved here.

## Done when

- [x] One command starts the application on a new Linux computer, and the page opens in a browser.
- [x] The user changes the language between English, Ukrainian and Hebrew, and the Hebrew page goes from right to left.
- [x] The page fits a phone screen, so that later pages start from a layout that does.
- [x] A check fails when a text for users is not translated.
- [x] One command makes an invented tree of any size, and the chosen storage reads four generations from one million
  people in under one second.
- [x] CI runs all tests on every pull request.
- [x] The `context`, `check` and `next` commands give agents what the domain tasks of E002 need.

## Requirements

- Languages: MAP-011, MAP-012

The first page also follows MAP-010, which is planned in M05, and the storage test uses MAP-007, which is planned in E005.
