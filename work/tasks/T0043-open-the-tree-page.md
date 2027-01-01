---
id: T0043
title: Open a tree on its tree page
epic: E003
status: done
depends: [T0041]
spec: [KIN-026, MAP-010, MAP-012, MAP-013]
decisions: [D0004, D0007]
---

## Goal

Opening a tree shows a page that fills the window, with the first person in the middle and three tabs: Family, People and Settings.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: the server, and all other people in the tree. They come in T0046

## Start here

- The name of the tree and the tabs are in the line at the top of the window. On a phone, they stay in one or two short lines. The settings that are now on the page of
  the tree move to their own tab.
- The tree needs all the height that is left, so the state of the server must not take a whole line at the bottom of this page.
- The address holds the person in the middle, as in `/trees/<tree>?around=<person>`. Without it, the page asks the server who is first.
- The text of all pages changes to the font IBM Plex Sans. Hebrew letters are in a separate family, IBM Plex Sans Hebrew. Take both from the `@fontsource` packages, so
  that the browser loads them from our server and not from another company.

## Acceptance criteria

- [x] KIN-026: a tree opens around its first person. The list of people and the settings are one press away.
- [x] KIN-026: an empty tree offers to add the first person. After saving, the tree opens around them.
- [x] An address with a person who is not in the tree says so, and offers to open the tree around the first person.
- [x] The button "back" of the browser returns to the person who was in the middle before.
- [x] MAP-010, MAP-012: on a phone 360 pixels wide, in all three languages, the page itself does not move sideways.
- [x] MAP-013: all texts are easy to read in the light and the dark theme.
- [x] The browser sends no request to another server.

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
