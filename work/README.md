# Work

Milestones, epics and tasks, one Markdown file each. The milestones are numbered in the order we plan to build them.

| Kind | File | Template |
| :-- | :-- | :-- |
| Milestone | `milestones/M01-short-name.md` | [milestone.md](../docs/templates/milestone.md) |
| Epic | `epics/E001-short-name.md` | [epic.md](../docs/templates/epic.md) |
| Task | `tasks/T0001-short-name.md` | [task.md](../docs/templates/task.md) |

## Fields

Each file starts with fields between `---` lines. A field is `name: value` or `name: [a, b]`, on one line.

| Field | Used in | Meaning |
| :-- | :-- | :-- |
| `id` | all | Same as the start of the file name. Never reused |
| `title` | all | Starts with a verb |
| `status` | all | `todo`, `done` or `dropped` |
| `milestone` | epic | The milestone it belongs to |
| `epic` | task | The epic it belongs to |
| `depends` | task | Tasks that must be done first |
| `spec` | task | Requirement IDs. Empty only for work with no visible behaviour, such as build setup |
| `decisions` | task | Decision IDs from `docs/decisions/` |

There is no status for work in progress or blocked work. The pushed branch of the task shows the first, and
`depends` gives the second. This avoids merge conflicts and stale boards.

Files stay in place when they are done. If two branches take the same new ID, `check` fails, and the later branch
takes the next free one.

## From requirements to work

Each requirement is planned in one place, under "Requirements" in a milestone. When the milestone is next, we write its epics
and move the requirements into them. So a milestone without epics is only a direction, and is easy to change.
