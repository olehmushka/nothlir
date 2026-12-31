---
id: T0008
title: Serve the web client from the server
epic: E001
status: done
depends: [T0001, T0002]
spec: []
decisions: [D0005, D0007]
---

## Goal

One program gives both the page and the API, so there is one address to open.

## Scope

- Change: `server/`
- Leave alone: `web/`, and how the application is packaged, which is T0009

## Start here

- `NOTHLIR_WEB_DIR` is the folder with the built client. When it is empty, the server gives only the API, as in development.
- Later pages have addresses of their own, such as `/trees/1`. The server must answer them with `index.html`.
- Vite puts a hash in the names of files under `assets/`, so browsers may keep them for ever. They must not keep `index.html`.
- Test with a small folder made by the test, not with the real build.

## Acceptance criteria

- [x] `GET /` returns `index.html`, and so does an unknown address such as `/trees/1`.
- [x] An unknown address under `/api/` returns status 404 and not the page. So does a missing file under `/assets/`.
- [x] Files under `/assets/` may be kept by the browser for a year. `index.html` is checked again each time.
- [x] A request can never read a file outside the folder.
- [x] When the folder is set but has no `index.html`, the program stops at the start with a clear error.

## Verify

```sh
go -C server vet ./...
go -C server test ./...
go -C tools/work run . check
```
