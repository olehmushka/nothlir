---
id: T0007
title: Show on the page if the server works
epic: E001
status: todo
depends: [T0003, T0006]
spec: [MAP-011]
decisions: [D0005]
---

## Goal

The page asks the server for its health and shows the answer. This is the first path through the page, the server and the database.

## Scope

- Change: `web/`
- Leave alone: the server, and a general way to describe messages between the server and the client. That is decided before E002

## Start here

- The server sends codes, and the client chooses the text. The server never sends text for users.
- In development, let Vite pass requests for `/api` to `127.0.0.1:8080`. Then the server needs no rules for other origins.
- A server that is not running gives a network error, and Vite may answer with status 500. Both mean "no connection".

## Acceptance criteria

- [ ] The page shows one of three states: everything works, the database is unavailable, or there is no connection to the server.
- [ ] While the page waits for the answer, it says so.
- [ ] The user can ask again without loading the page again.
- [ ] MAP-011: every state has a text in all three languages.
- [ ] A screen reader is told when the state changes.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web test
npm --prefix web run build
npm --prefix web run check:messages
go -C tools/work run . check
```
