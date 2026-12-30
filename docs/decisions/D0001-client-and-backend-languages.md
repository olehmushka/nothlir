---
id: D0001
title: Qt and Rust for the client, Go for the backend
status: accepted
---

## Context

The web version comes first, then desktop for Linux, then for Windows, with mobile later. Only the desktop
client works offline, on heavily related data. It syncs later. Robustness and performance matter more than one shared UI for every platform.

## Decision

The desktop client uses Qt for the UI and Rust for its core. The backend uses Go. All of it lives in this
one repository.

## Consequences

- Agents and people need toolchains for Qt, Rust and Go.
- Mobile clients may be separate applications.
- The web client is decided in [D0005](D0005-web-version.md).
- Still open: the bridge between Qt and Rust, the mobile UI, and the storage
  engines.
