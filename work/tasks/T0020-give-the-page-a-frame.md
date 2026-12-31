---
id: T0020
title: Give the pages a frame and a style
epic: E002
status: done
depends: [T0007, T0010]
spec: [MAP-010, MAP-012, MAP-013]
decisions: [D0007]
---

## Goal

All pages share a frame with a header, and have one simple, compact and modern style. Each page has its own address.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: pages for trees and people

## Start here

- Use `react-router` for the addresses. The server already gives the page for every unknown address outside `/api/`.
- Put colours, spaces and text sizes in CSS variables in one file. Later pages use only these.
- Style the React Aria controls that exist, and a button, a text field and a dialog. Do not add a library of styles.
- Comfort and speed matter more than decoration: small spaces, no slow animations, and everything works with the keyboard.
- Stylelint already refuses `left` and `right` in CSS, so use `inline-start` and `inline-end`.
- Move the state of the server to a small place in the frame. The browser tests look for its text.

## Acceptance criteria

- [x] An unknown address shows a "page not found" page with a link to the first page.
- [x] MAP-013: the page follows the light or dark setting of the device, and the contrast of text is at least 4.5 to 1 in both.
- [x] MAP-010: at a width of 360 pixels, no page moves sideways in any language.
- [x] MAP-012: in Hebrew, the frame goes from right to left.
- [x] The pull request shows screenshots in light, dark, Hebrew and phone size.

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
