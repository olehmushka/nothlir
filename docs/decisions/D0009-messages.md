---
id: D0009
title: One OpenAPI file describes the messages
status: accepted
---

## Context

The server is written in Go and the web client in TypeScript ([D0005](D0005-web-version.md)). If each side describes the messages by hand, they
can stop fitting together, and only a user finds out. OpenAPI is a common format for describing the addresses and messages of a server.

## Decision

`api/openapi.yaml` is written by hand, in OpenAPI 3.1. The types on both sides are made from it, and a wrong use does not compile.

- For Go, `oapi-codegen` makes the types and the "strict" server for `net/http`.
- For TypeScript, `openapi-typescript` makes the types, and `openapi-fetch` sends the requests.
- The generated files are committed, so a build needs no extra step. CI makes them again and fails when they differ.
- Generated types stay in the adapters. The domain has its own types.
- An error has a code such as `name_changed`, and never a text for users. The client chooses the text (MAP-011).

## Alternatives

- **Go types first, and TypeScript made from them.** There is less to write. But Go types can't say everything, such as which values are allowed.
- **gRPC or Connect.** The types are strict too. But messages are harder to read in a browser, and other programs know OpenAPI better.
- **GraphQL.** The client chooses what to read. But the server becomes more complex, and it is harder to keep every read fast (MAP-007).

## Consequences

- An agent changes the OpenAPI file first, and then both sides.
- We tried these tools on a small example, with TypeScript 6. `openapi-typescript` 7 asks for TypeScript 5, so `package.json` needs an `overrides`
  entry until it supports version 6.
- All four use the MIT or Apache 2.0 licence, which fits [D0004](D0004-licence.md).
