---
id: D0007
title: React for the web client
status: accepted
---

## Context

AI agents write most of the code. The client needs three languages, right-to-left layout, phone screens, and a tree view that
stays smooth in a very large tree.

## Decision

The web client uses React, built with Vite. It is a set of static files that the Go server serves, and it has no server of its own.

- Buttons, menus and other controls come from React Aria, which has texts in Ukrainian and Hebrew and supports right to left.
- Texts for users go through `react-intl`, in the ICU message format. It handles the plural forms of Ukrainian and Hebrew.
- `react-intl` and React Aria each need to be told the language. One place in the client must set both.
- The tree view must draw only what is visible. Reviews must watch that it does not draw the same thing too often.

## Alternatives

- **Svelte.** It needs less code and is easier to read. But agents know it less well, and it has fewer ready parts. In
  [Web-Bench](https://arxiv.org/pdf/2505.07473), from 2025, four of six models did best with React, and none did better with Svelte.
- **Vue.** It is simple and popular, but has fewer ready parts for right to left. No model in that test did better with it than with React.

## Consequences

- React does not make a large tree smooth by itself. How the tree view draws is decided in [D0011](D0011-tree-drawing.md).
- React code can draw the same thing too often.
