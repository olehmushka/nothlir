---
id: T0009
title: Start the application with one command
epic: E001
status: done
depends: [T0003, T0008]
spec: []
decisions: [D0006]
---

## Goal

Someone with a new Linux computer and Docker or Podman gets a working application with one command.

## Scope

- Change: `Dockerfile`, `.dockerignore`, `compose.yaml`, `README.md`
- Leave alone: code in `server/` and `web/`, and anything for a public server, which is M05

## Start here

- The command is `docker compose up`. It builds the web client and the server, and starts them with PostgreSQL.
- Inside a container the server must listen on all addresses. So `compose.yaml` must publish the port only on `127.0.0.1`,
  because there is no sign-in yet. Do not publish the port of PostgreSQL.
- The server stops when it can't reach the database at the start. So it must wait until PostgreSQL is ready.
- From version 18, the official PostgreSQL image keeps its data in a different folder than before. Read its documentation before you choose the
  path of the volume.

## Acceptance criteria

- [x] On a computer with only Git and Docker, `docker compose up` starts everything, and `http://127.0.0.1:8080` shows the page.
- [x] The page can't be opened from another computer in the network.
- [x] Data in the database is still there after `docker compose down` and `docker compose up`.
- [x] The server does not run as root in its container.
- [x] `README.md` says how to start the application, and how to start the parts for development.

## Verify

```sh
docker compose up --build --detach --wait
curl --fail http://127.0.0.1:8080/api/health
curl --fail http://127.0.0.1:8080/
docker compose down
go -C tools/work run . check
```
