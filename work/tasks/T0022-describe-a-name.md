---
id: T0022
title: Describe a name and its forms in the domain
epic: E002
status: todo
depends: [T0018]
spec: [ONT-040, ONT-045, GEN-040, GEN-042]
decisions: [D0005, D0010]
---

## Goal

The Genealogy context has a type for a name with its forms, and it follows the rules of the spec. Nothing is saved yet.

## Scope

- Change: `server/internal/genealogy/`
- Leave alone: storage, messages, and the types nickname and other

## Start here

- Copy the shape of `server/internal/trees`, with its test that the domain imports no storage, network or `uber.fx`.
- A name is a claim: it has an ID, a status and a version. Every status is open for now.
- The script, such as `Cyrl` or `Latn`, comes from the letters of the full name, so the user never enters it. The Go package `unicode` knows the scripts.
- The full name is optional when a form is made. Without it, the domain makes it from the parts. With it, the text stays as it was given.
- Keep the examples of the tests as data, as D0005 says.

## Acceptance criteria

- [ ] ONT-040: a name has one or more forms, and exactly one is the original. Without a form in the asked language, the original is given.
- [ ] GEN-040: a form with only a given name, only a surname or only a full name is accepted. A form with no text is refused.
- [ ] GEN-040: "Olena" and "Koval" give "Olena Koval", and a corrected full name stays as it is. A patronymic, prefix and suffix are kept.
- [ ] GEN-042: with two forms in one language, the first one that was added is given.
- [ ] ONT-045: Ukrainian, Hebrew and Polish names keep every letter and mark, and get the right script.
- [ ] Spaces at both ends are removed. The types are birth, married and religious, and another type is refused.

## Verify

```sh
go -C server vet ./...
go -C server test ./...
go -C tools/work run . check
```
