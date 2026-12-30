---
id: D0005
title: Go holds the genealogy rules, and the web client is TypeScript
status: accepted
---

## Context

The web version comes first ([D0001](D0001-client-and-backend-languages.md)). We had to choose where the rules of the domain
live, and how the pages are made. The desktop application will need the same rules later, without a server.

## Decision

The Go server holds all domain rules, with hexagonal architecture and `uber.fx`. The web client is written in TypeScript. It
shows data and sends commands, but does not decide what the rules allow.

## Alternatives

- **Rules in Rust, shared by the server and the desktop application.** The rules would be written once. But the start is
  slower, and the owner knows Go much better than Rust.
- **Go with pages made on the server.** There would be one language. But a large tree that the user moves and opens needs
  much code in the browser anyway.

## Consequences

- The offline desktop application must reuse the Go code or repeat the rules in Rust. This is decided before M06.
- Tests of the rules should keep their examples as data where possible, so that a second implementation can run them too.
- The database is decided in [D0006](D0006-database.md), and the TypeScript framework in [D0007](D0007-web-framework.md).
