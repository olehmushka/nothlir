---
id: M06
title: Work on Linux without the internet
status: todo
---

## Goal

A researcher can use a desktop application on Linux, with trees stored on their own computer.

## Done when

- [ ] With the network off, the owner can do on Linux what M01 to M04 allow on the web.
- [ ] A tree moves between the web and the desktop as a GEDCOM file, without loss.

## Before it starts

- Decide the bridge between Qt and Rust, and the local storage.
- Decide if the desktop application reuses the Go rules or repeats them in Rust
  ([D0005](../../docs/decisions/D0005-web-version.md)).

## Not included

- Sync. It comes in M07.
