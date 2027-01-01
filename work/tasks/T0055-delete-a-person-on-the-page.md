---
id: T0055
title: Delete a person on the page
epic: E003
status: todo
depends: [T0048, T0053]
spec: [GEN-017, GEN-025, MAP-009, MAP-010]
decisions: [D0007, D0012]
---

## Goal

The user deletes a person from the panel, after seeing what will be lost.

## Scope

- Change: `web/`, `e2e/`
- Leave alone: the list of deleted people (T0056)

## Start here

- Follow the question before the deletion of a name. This question also has the list of links, which can be long, so it must scroll on a phone.
- When people lose their path, the question has a third answer: remove only the names and facts. Show it first, and explain it in one sentence.
- After the deletion, the tree may have lost the person in its middle. Then show it around the nearest relative who is left, or around the first person.

## Acceptance criteria

- [ ] GEN-017: before Antony is deleted, the question names Ann, Kevin and Elizabeth with their links. It says that these people stay.
- [ ] GEN-025: for a person who joins two parts, the user can keep them without a name. The card then says that the name is not known.
- [ ] GEN-025: when the server does not know, the text says "may", and the same offer is there.
- [ ] After the deletion, the tree is drawn again without the person, and the focus is on a card that exists.
- [ ] MAP-009: when the links changed in another window, the question shows the current ones and asks again.
- [ ] MAP-010: all of this works by touch on a phone 360 pixels wide.

## Verify

```sh
npm --prefix web ci
npm --prefix web run lint
npm --prefix web run check:messages
npm --prefix web test
npm --prefix web run build
docker compose up --build --detach --wait
npm --prefix e2e ci
npm --prefix e2e test
docker compose down
go -C tools/work run . check
```
