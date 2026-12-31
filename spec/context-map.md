# Context map

The domain is split into bounded contexts. Each one has its own model and rules, and owns its data. This file says who owns
what and how they work together. The concepts are in the [ontology](ontology.md).

Requirement prefix: `MAP`

## The contexts

| Context | Answers the question | Owns | Kind |
| :-- | :-- | :-- | :-- |
| Genealogy | What do we claim about people, and which claim do we accept? | Person, Union, Event and all claims, conflicts, merging | Core |
| Kinship | How are these people related, and what does the tree look like? | Nothing. It calculates paths, generations and tree views | Core |
| Sources | Where does the information come from? | Source, Repository, Citation, Media | Supporting |
| Places | Where was it, and what was it called then? | Place, its names and its "part of" links | Supporting |
| Trees | Whose tree is it, and who may see or change it? | Tree, members and their roles | Supporting |
| Search | Where is the person, place or source I am looking for? | Nothing. It keeps an index of the others | Supporting |
| Exchange | How do we move data in and out? | Import and export jobs, their reports, and GEDCOM data we do not understand | Supporting |

Sign-in is not our domain. Trees only needs to know which user is asking.

Two contexts come later: **Sync**, for the offline desktop application, and **Organizations**, for military units and others.

## How they work together

An arrow means "uses". The context at the start of the arrow knows the other one, but not the reverse.

```mermaid
flowchart TD
  Exchange --> Genealogy & Sources & Places
  Search --> Genealogy & Sources & Places
  Kinship --> Genealogy
  Genealogy --> Sources & Places
  Genealogy & Sources & Places & Exchange & Search & Kinship --> Trees
```

There are three ways to work together:

- **Ask:** one context asks another for an answer and waits for it.
- **Command:** one context asks another to change something. The owner checks its own rules and may refuse.
- **Event:** a context tells that something happened. It does not know who listens.

| From | To | How | What for |
| :-- | :-- | :-- | :-- |
| All others | Trees | Ask | May this user read or change this tree? |
| Genealogy | Sources | Ask | Does this citation exist, and how reliable is it? |
| Genealogy | Places | Ask | Does this place exist, and is one place inside another? |
| Kinship | Genealogy | Ask | Parentages and unions around a person, with the shown claims |
| Genealogy, Sources, Places | Search, Kinship | Event | Something was added, changed, merged or deleted |
| Sources | Genealogy | Event | The reliability of a citation changed, so the shown claim may change |
| Places | Genealogy | Event | A place moved or was merged, so a conflict may appear or disappear |
| Exchange | Trees | Command | Create the tree for an import |
| Exchange | Genealogy, Sources, Places | Command | Save what an import found |
| Exchange | Genealogy, Sources, Places | Ask | Read a tree for export |

### Example: the user adds a birth date from a church register

1. Sources saves the citation: the register, the page and the text.
2. Genealogy asks Trees if the user may change the tree, and asks Sources if the citation exists.
3. Genealogy saves the claim. It finds another date that disagrees, so there is now a conflict.
4. Genealogy tells that the person changed. Search updates its index.

## Shared words

All contexts share a few small types, and nothing else: IDs, dates (ONT-042) and text in a language. A change to one of them
affects every context, so it needs its own pull request.

## Rules

### MAP-001: Only the owner changes its data

Other contexts send a command to the owner. They never write its data directly.

### MAP-002: An ID is unique everywhere and never changes

It can be created without asking a server, so the offline desktop application can use the same IDs later.

### MAP-003: Every request checks access first

A user who is not a member of a tree can't learn that it exists. A member can see everything in it.

### MAP-004: Something in use is not deleted silently

Sources and Places do not know who uses them. So the application asks Genealogy before it sends the command to delete.

- Given a source that three claims cite, when the user deletes it, then the application shows the three claims and asks first.

### MAP-005: Calculated data can be rebuilt

The search index and all kinship results can be deleted and made again from their owners. They are never the only copy.

### MAP-006: Every change is recorded

The record says who made the change, when, and what the value was before. Undo, history and sync will need it.

### MAP-007: The size of the tree does not slow down daily work

In a tree with one million people, opening a person or a view of four generations takes under one second on the
server. No action, except import, export and rebuilding, reads the whole tree.

### MAP-008: GEDCOM words stay in Exchange

Exchange translates between GEDCOM and our concepts. The other contexts do not know that GEDCOM exists.

### MAP-009: A change never silently replaces a newer change

This can happen even with one user and two open windows.

- Given a person open in two windows, when both change the same claim, then the second save is refused and shows the newer value.

### MAP-010: The web version works on a phone

Everything that a user can do in a browser on a computer also works in a browser on a phone, by touch. Pages fit the width of
the screen, and only the tree view needs to be moved sideways. An application for phones comes much later.

- Given a phone with a screen 360 pixels wide, when a relative opens a person, then they can read and use the whole page without moving it sideways.

### MAP-011: The interface works in the language of the user

The first languages are English, Ukrainian and Hebrew. The first visit uses the language of the browser if it is one of these, and
English if not. The user can change the language at any time, and the browser remembers it.

- Given a browser set to Ukrainian, when the user opens Nothlir for the first time, then the page is in Ukrainian.
- Given a user who changed the language to Hebrew, when they open the page again, then it is in Hebrew.

### MAP-012: The page follows the direction of the language

In Hebrew, the whole page goes from right to left. A name in another language keeps its own direction inside the page.

- Given the interface in Hebrew, when the page shows the name "Olena Koval", then the letters of the name go from left to right.

### MAP-013: The page can be light or dark

It follows the setting of the device. Text is easy to read in both.
