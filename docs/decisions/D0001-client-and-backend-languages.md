---
id: D0001
title: Qt and Rust for the client, Go for the backend
status: accepted
---

## Context

The first platform is desktop Linux, then Windows, with mobile later. The client works offline on heavily
related data. Robustness and performance matter more than one shared UI for every platform.

## Decision

The desktop client uses Qt for the UI and Rust for its core. The backend uses Go. All of it lives in this
one repository.

## Consequences

- Agents and people need toolchains for Qt, Rust and Go.
- Mobile clients may be separate applications.
- Still open: the bridge between Qt and Rust, the mobile UI, and the storage engines.
