---
id: T0001
title: Start an empty server
epic: E001
status: done
depends: []
spec: []
decisions: [D0005]
---

## Goal

A Go server starts, answers one health request and stops cleanly. All server code is added to it later.

## Scope

- Change: `server/`, a new CI workflow in `.github/workflows/`
- Leave alone: the database, the web client and any domain code

## Start here

- The module is `github.com/olehmushka/nothlir/server`. The program is in `server/cmd/nothlir`.
- Code that belongs to no context, such as the HTTP server and settings, goes in `server/internal/platform/`. Each bounded context
  will get `server/internal/<context>/` with `domain`, `app` and `adapters`. Do not create empty folders for them.
- Use the router of the standard library. `uber.fx` starts and stops the parts, and only code that wires them imports it.
- There is no sign-in until M05. So the default address must be `127.0.0.1:8080`, and never all network addresses.
- Follow `.github/workflows/work.yml` for the CI workflow.

## Acceptance criteria

- [x] `GET /api/health` returns status 200 and `{"status":"ok"}`.
- [x] The environment variable `NOTHLIR_ADDRESS` changes the address, and a test proves the default is `127.0.0.1:8080`.
- [x] When the program is told to stop, a request that has started is finished first.
- [x] An address that is already in use stops the program with a clear error and a non-zero exit code.
- [x] CI runs the server tests on every pull request.

## Verify

```sh
go -C server vet ./...
go -C server test ./...
go -C tools/work run . check
```
