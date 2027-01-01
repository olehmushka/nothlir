/** A rectangle by its left top corner. */
export interface Box {
  x: number;
  y: number;
  width: number;
  height: number;
}

/** The size of the window in the page that shows the tree. All sizes are in pixels. */
export interface WindowSize {
  width: number;
  height: number;
}

/** Where the tree is in the window: first its size changes by k, and then it moves by x and y. */
export interface View {
  k: number;
  x: number;
  y: number;
}

/** The whole tree, in its normal size. Its left top corner is 0, 0. */
export interface Content {
  width: number;
  height: number;
  /** The label of the first row needs this space above the cards. */
  labelHeight: number;
}

/** The tree can't get larger than this. */
export const largest = 2;
/** The tree can always get at least as small as this, and smaller when it does not fit into the window. */
const small = 0.5;
/** In this size, the names on a card can still be read. */
const readable = 0.75;
/** The free space around a card or the tree, in the pixels of the window. At the top there are buttons. */
const edge = 16;
const topEdge = 60;

/**
 * KIN-026: shows the tree in its normal size. When it is larger than the window, the person is as near to the middle as
 * possible, but no side of the window stays empty.
 */
export function startAt(tree: Content, person: Box, size: WindowSize): View {
  const along = (length: number, before: number, place: number, cardLength: number, space: number) => {
    if (length + 2 * before <= space) return (space - length) / 2;
    return Math.min(before, Math.max(space - before - length, space / 2 - (place + cardLength / 2)));
  };
  return {
    k: 1,
    x: along(tree.width, edge, person.x, person.width, size.width),
    y: along(tree.height, tree.labelHeight, person.y, person.height, size.height),
  };
}

/** Shows the whole tree, but never larger than its normal size. */
export function fitAll(tree: Content, size: WindowSize): View {
  const width = Math.max(1, size.width - 2 * edge);
  const height = Math.max(1, size.height - topEdge - edge);
  const wholeHeight = tree.height + tree.labelHeight;
  const k = Math.min(1, width / tree.width, height / wholeHeight);
  const view = {
    k,
    x: (size.width - tree.width * k) / 2,
    y: topEdge + (height - wholeHeight * k) / 2 + tree.labelHeight * k,
  };
  return keepNear(view, tree, size);
}

export function smallest(tree: Content, size: WindowSize) {
  return Math.min(small, fitAll(tree, size).k);
}

/** Moves the tree as little as possible, so that the whole card is visible and can be read. */
export function showCard(view: View, card: Box, size: WindowSize): View {
  const width = Math.max(1, size.width - 2 * edge);
  const height = Math.max(1, size.height - topEdge - edge);
  const k = Math.min(Math.max(view.k, readable), width / card.width, height / card.height);
  // When the size changes, the middle of the card stays in its place first.
  const along = (from: number, place: number, length: number, start: number, space: number) => {
    const moved = from + (place + length / 2) * (view.k - k);
    return Math.min(Math.max(moved, start - place * k), start + space - (place + length) * k);
  };
  return {
    k,
    x: along(view.x, card.x, card.width, edge, width),
    y: along(view.y, card.y, card.height, topEdge, height),
  };
}

/** Changes the size of the tree around the middle of the window. */
export function zoomBy(view: View, factor: number, tree: Content, size: WindowSize): View {
  const k = Math.min(largest, Math.max(smallest(tree, size), view.k * factor));
  const along = (from: number, space: number) => space / 2 - ((space / 2 - from) * k) / view.k;
  return keepNear({ k, x: along(view.x, size.width), y: along(view.y, size.height) }, tree, size);
}

/** The middle of the window is always over the tree, so nobody can lose the tree. */
export function keepNear({ k, x, y }: View, tree: WindowSize, size: WindowSize): View {
  const along = (from: number, length: number, space: number) =>
    Math.min(space / 2, Math.max(space / 2 - length * k, from));
  return { k, x: along(x, tree.width, size.width), y: along(y, tree.height, size.height) };
}

/** The part of the tree that the window shows, with more on each side. The share 0.5 adds half a window. */
export function visiblePart({ k, x, y }: View, { width, height }: WindowSize, more: number): Box {
  return {
    x: (-x - width * more) / k,
    y: (-y - height * more) / k,
    width: (width * (1 + 2 * more)) / k,
    height: (height * (1 + 2 * more)) / k,
  };
}

export function isInside(inner: Box, outer: Box) {
  return (
    inner.x >= outer.x &&
    inner.y >= outer.y &&
    inner.x + inner.width <= outer.x + outer.width &&
    inner.y + inner.height <= outer.y + outer.height
  );
}

export function touches(a: Box, b: Box) {
  return a.x <= b.x + b.width && b.x <= a.x + a.width && a.y <= b.y + b.height && b.y <= a.y + a.height;
}
