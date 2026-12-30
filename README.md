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
| [spec/](spec/README.md) | What the product must do: the ontology and the DDD bounded contexts |
| [work/](work/README.md) | Milestones, epics and tasks |
| [tools/work/](tools/work/) | A small Go tool that checks and queries the spec and the work files |

## Daily commands

Go is the only requirement. Run these from the repository root.

```sh
go -C tools/work run . next            # tasks that can start now
go -C tools/work run . context T0001   # everything needed to do one task
go -C tools/work run . board           # progress by milestone and epic
go -C tools/work run . check           # the check CI runs
```

## Licence

Nothlir is free software under the GNU Affero General Public License, version 3 or any later version
(`AGPL-3.0-or-later`). The full text is in [LICENSE](LICENSE).
