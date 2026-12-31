# Nothlir

An open source application for genealogy: people, their relations and generations. The web version comes
first, then the desktop version. Other kinds of organizations of people come later.

## Where things are

| Path | What it holds |
| :-- | :-- |
| [AGENTS.md](AGENTS.md) | Rules for every AI agent that works here, whatever the vendor |
| [docs/process.md](docs/process.md) | How an idea becomes a spec, a task and merged code |
| [docs/decisions/](docs/decisions/) | Decisions that are costly to reverse, and why they were made |
| [docs/templates/](docs/templates/) | Files to copy for a new spec, milestone, epic, task or decision |
| [api/openapi.yaml](api/openapi.yaml) | The messages between the server and its clients |
| [spec/](spec/README.md) | What the product must do: the ontology and the DDD bounded contexts |
| [work/](work/README.md) | Milestones, epics and tasks |
| [tools/work/](tools/work/) | A small Go tool that checks and queries the spec and the work files |

## Start the application

You need Git and Docker with Compose, or Podman with a Compose program. Run this from the repository root:

```sh
docker compose up
```

With Podman, the command is `podman compose up`. The first start takes some minutes, because it builds the application.
Then open <http://127.0.0.1:8080>. Only your computer can open this address, because there is no sign-in yet.

- To stop, press Ctrl+C, or run `docker compose down`. Your data stays.
- After you get new code, run `docker compose up --build`.
- `docker compose down --volumes` **deletes all your data**.

## Start the parts for development

You need Go 1.26 or later, Node.js 26 or later, and Docker or Podman for the database. If the application from the section
above is running, stop it first, because it uses the same port.

Start the database. It keeps no data after it stops:

```sh
docker run --rm --detach --name nothlir-dev --env POSTGRES_PASSWORD=dev --publish 127.0.0.1:54321:5432 docker.io/library/postgres:18
```

Start the server. Wait a few seconds after the first command, because the server stops if the database is not ready:

```sh
NOTHLIR_DATABASE_URL='postgres://postgres:dev@127.0.0.1:54321/postgres?sslmode=disable' go -C server run ./cmd/nothlir
```

In another terminal, start the web client. Open the address that it prints. The page changes when you change the code:

```sh
npm --prefix web ci
npm --prefix web run dev
```

To stop the database, run `docker stop nothlir-dev`.

## Change the messages

The server and the web client use types made from [api/openapi.yaml](api/openapi.yaml). After you change this file, make the
types again, and commit them. You need Go, Node.js and the packages from `npm --prefix web ci`:

```sh
go -C api generate
```

Do not change the generated files by hand. CI makes them again, and fails when they differ.

## Daily commands

Go is the only requirement for these. Run these from the repository root.

```sh
go -C tools/work run . next            # tasks that can start now
go -C tools/work run . context T0001   # everything needed to do one task
go -C tools/work run . board           # progress by milestone and epic
go -C tools/work run . check           # the check CI runs
```

## Licence

Nothlir is free software under the GNU Affero General Public License, version 3 or any later version
(`AGPL-3.0-or-later`). The full text is in [LICENSE](LICENSE).
