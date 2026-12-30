# Exchange

This context moves trees in and out of the application as GEDCOM files. It translates between GEDCOM words and our concepts, so
that no other context needs to know GEDCOM.

Requirement prefix: `EXC`

## Ontology concepts used

All of them, from the [ontology](../ontology.md).

## Model

| Name | Kind | Meaning and identity |
| :-- | :-- | :-- |
| Import | Aggregate | One file that a user brought in: its state, report and the tree it made. Known by ID |
| Export | Aggregate | One request for a file: the tree, the GEDCOM version, its state and report. Known by ID |
| Report | Entity | What was read or written, and every problem with its line in the file |
| Kept data | Entity | A part of the file that we do not understand, and the person, union, event or source it belongs to |

An import or export is **waiting**, **running**, **done**, **failed** or **cancelled**.

## Commands and events

| Command | Event on success |
| :-- | :-- |
| Start or cancel an import | ImportStarted, then ImportDone, ImportFailed or ImportCancelled |
| Start or cancel an export | ExportStarted, then ExportDone, ExportFailed or ExportCancelled |

## Links to other contexts

It asks Trees to create the new tree, and sends commands to Genealogy, Sources and Places. For export it reads from all four.

## How GEDCOM maps to our concepts

| GEDCOM | Ours |
| :-- | :-- |
| `INDI` | Person |
| `FAM` with two partners | Union |
| `CHIL` in a `FAM` | One parentage for each partner in that family. `PEDI` gives the kind, and "birth" is used when it is missing |
| `MARR`, `DIV` and other family events | Events of the union |
| `NAME`, with `TRAN` (7) or `FONE` and `ROMN` (5.5.1) | Name with its forms |
| `BIRT`, `DEAT` and other personal events | Event with participation of the person |
| Several `BIRT` in one person | One birth with several claims (EXC-013) |
| `OCCU`, `RESI` and other attributes | Attribute |
| `NO` (7) | Absence |
| `ASSO` | Participation when it is in an event, else association |
| `PLAC` | Place, with one "part of" link for each part after a comma |
| `SOUR`, `REPO`, `OBJE` | Source and citation, repository, media link |
| `QUAY` 3, 2, 1, 0 | Reliability: Direct, Later, Doubtful, Unreliable |

## Requirements: import

### EXC-001: GEDCOM 5.5.1 and 7 can be imported

Files with small mistakes that are common in real programs are read too, and each mistake is in the report.

### EXC-002: An import makes a new tree

The first version does not import into a tree that already has data.

### EXC-003: An import is complete or changes nothing

- Given an import that fails in the middle, then no new tree exists, and the report says why.

### EXC-004: Nothing is lost silently

Data that we do not understand is kept with the person, union, event or source it belongs to. The user can see it, and it is
written again on export.

- Given a person with the private tag `_ABC`, when the file is imported and exported to the same version, then `_ABC` is there again.

### EXC-005: The user gets a report

It shows how many people, unions, events, places and sources were read, and lists each problem with its line number.

### EXC-006: Broken family links do not stop an import

- Given a file where a person is their own ancestor, then the parentage that closes the circle is imported as rejected, and is in the report.

### EXC-007: The same couple in two family records becomes one union

All events and children of both records are kept.

### EXC-008: One partner is enough

A family with children and one parent gives only parentages. A marriage with one known partner gives a union with a person
without a name (ONT-024).

### EXC-009: Sex is never guessed from the family record

GEDCOM calls the partners "husband" and "wife", but the sex comes only from the person's own record.

### EXC-010: Dates keep their words and calendar

Julian, Hebrew and French Republican dates stay as they are. A date that can't be read is kept as text and is in the report.

### EXC-011: The same place text becomes one place

- Given 200 events with the place "Lviv, Ukraine", then one place Lviv is created, and it is part of one place Ukraine.

### EXC-012: The text encoding is found from the file

UTF-8, UTF-16 and the old ANSEL encoding are read correctly. If the file does not say its encoding clearly, the user sees some names and can choose
another one before the import starts.

### EXC-013: The first of several values is accepted

In GEDCOM the first value is the preferred one. The values that disagree with it stay open, so the user still sees the conflict.

- Given a person with a first `BIRT` of 1901 and a second of 1903, then 1901 is accepted and shown, and is marked as disputed.

## Requirements: export

### EXC-020: The user chooses GEDCOM 5.5.1 or 7

5.5.1 is suggested first, because more programs can read it.

### EXC-021: The shown value is written first

Other claims that are not rejected follow it with their citations, because GEDCOM programs treat the first as preferred.

### EXC-022: What GEDCOM can't hold is written with private tags

Examples are rejected claims, the period of a place name, and our own IDs. Other programs may ignore these tags. The report lists
what they will not see.

### EXC-023: A tree survives a round trip

When a tree is exported and the file is imported again, all things, claims and their statuses are the same. The members, the
history of changes and the undo of merges are not in the file.

### EXC-024: Children are in one family record for each pair of parents

- Given Ann with a child from Antony and a child from David, then the file has two family records with Ann, one child in each.

## Requirements: both

### EXC-030: Large files run in the background

The user sees the progress, can leave the page, and can cancel. A file with one million people does not need to fit in memory.
