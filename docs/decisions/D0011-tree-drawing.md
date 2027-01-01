---
id: D0011
title: The tree is drawn with HTML cards, SVG lines and our own layout
status: accepted
---

## Context

[D0007](D0007-web-framework.md) left open how the tree view is drawn. It must show a family of any shape, with each person once (KIN-020), work by touch,
in Hebrew and in dark mode, and stay smooth when E005 opens large trees. There are two questions: what draws the cards and lines, and what
calculates their places.

## Decision

- Each person is a card in HTML. The lines are in one SVG picture behind the cards.
- Only the cards and lines near the visible part exist in the page.
- Moving and zooming change one CSS transform. `d3-zoom` turns the mouse, wheel and fingers into this transform.
- The server gives people, links and generations (KIN-029). It does not know sizes in pixels.
- Our own function in the web client calculates the places from this answer. It is a plain function without React and without the page, so its tests
  are lists of people and places. It calculates from left to right, and the result is mirrored for Hebrew.

## Alternatives

To draw:

- **Canvas or WebGL**, for example with Konva or PixiJS. They draw many more things at once. But the focus of the keyboard, screen readers, text
  in two directions and the theme must all be built again by us.
- **React Flow.** It has moving, zooming and "draw only what is visible". But it is made for editors of diagrams, and most of it would be unused.

To calculate the places:

- **`relatives-tree`**, made for families. With the family in ONT-027 and one child for each of the two couples, a tree around Ann left out Kevin and
  Elizabeth, the parents of her former husband.
- **`dagre`**, made for any graph. It drew everyone, in the right rows. But it put the second husband between Ann and the first one, and we have
  little control over the order of partners and children.
- **`elkjs`**, also for any graph. It is the largest of the three, and it does not know what a couple is either. We did not try it.

## Consequences

- Our own layout is the hardest part of E003. The risk is smaller because a view in E003 is small, and the mockup already has a simple version.
- We measured simple cards and lines in Chromium, slowed down four times. With 2,000 cards, a move took about 19 ms for each picture, which is smooth
  enough. With 20,000 it took about 72 ms, which is not. So E005 needs "only what is visible", and can keep the rest.
- If a screen must ever show tens of thousands of people at once, the drawing can change to a canvas. The layout stays, because it does not draw.
- `d3-zoom` has the ISC licence, which fits [D0004](D0004-licence.md).
