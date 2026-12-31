---
id: T0017
title: Describe the messages in one file
epic: E002
status: done
depends: [T0007, T0008]
spec: [MAP-011]
decisions: [D0005, D0009]
---

## Goal

The server and the web client use types made from one OpenAPI file. The health message is the first one, and nothing changes for the user.

## Scope

- Change: `api/`, `server/internal/platform/httpserver/`, `web/src/health.ts`, `web/package.json`, the CI workflows, `README.md`
- Leave alone: new messages. The next tasks add them

## Start here

- Keep the present answers of `/api/health`, because `compose.yaml` and the browser tests use them.
- Keep `oapi-codegen` as a tool in its own Go module, so that its dependencies do not get into `server/go.mod`.
- By default, the generated Go code answers a wrong request with an English text. Replace all its error handlers, so that every error is JSON with a code.
- The page of another website must not be able to change data on the owner's computer. Go has `http.CrossOriginProtection` for this.
- The Vite server passes requests on from another port. Check that a change through it still works.

## Acceptance criteria

- [x] One command makes the Go and the TypeScript types, and `README.md` names it.
- [x] CI fails when a generated file does not fit `api/openapi.yaml`.
- [x] Tests of the health answer pass on both sides without changes to what they expect.
- [x] MAP-011: a wrong request and an unknown address under `/api/` get JSON with a code, and no text for users.
- [x] A request that changes data is refused when it comes from the page of another website.

## Verify

```sh
go -C server vet ./...
go -C server test ./...
npm --prefix web ci
npm --prefix web run lint
npm --prefix web test
npm --prefix web run build
go -C tools/work run . check
```
