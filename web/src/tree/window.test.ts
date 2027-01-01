import { describe, expect, test } from "vitest";

import { type Content, fitAll, isInside, keepNear, showCard, startAt, visiblePart } from "./window";

const phone = { width: 360, height: 540 };
const computer = { width: 1280, height: 700 };
const card = { width: 172, height: 78 };
const content = (width: number, height: number): Content => ({ width, height, labelHeight: 78 });

/** Where a card is in the window. */
const boxOf = ({ k, x, y }: { k: number; x: number; y: number }, place: { x: number; y: number }) => ({
  left: place.x * k + x,
  top: place.y * k + y,
  right: (place.x + card.width) * k + x,
  bottom: (place.y + card.height) * k + y,
});

describe("KIN-026: at the start", () => {
  test("a small tree is in the middle of the window, in its normal size", () => {
    expect(startAt(content(172, 78), { x: 0, y: 0, ...card }, computer)).toEqual({ k: 1, x: 554, y: 311 });
  });

  test.each([
    ["at the start of a row", 0],
    ["in the middle of a row", 900],
    ["at the end of a row", 5000 - 172],
  ])("the person %s is whole in the window of a phone, in the normal size", (_, x) => {
    const place = { x, y: 1840, ...card };
    const view = startAt(content(5000, 4000), place, phone);

    expect(view.k).toBe(1);
    const { left, top, right, bottom } = boxOf(view, place);
    expect(left).toBeGreaterThanOrEqual(0);
    expect(top).toBeGreaterThanOrEqual(0);
    expect(right).toBeLessThanOrEqual(phone.width);
    expect(bottom).toBeLessThanOrEqual(phone.height);
  });
});

test("KIN-026: a person in the middle of a large tree starts in the middle of the window", () => {
  const { left, top, right, bottom } = boxOf(
    startAt(content(5000, 4000), { x: 2000, y: 1840, ...card }, phone),
    { x: 2000, y: 1840 },
  );

  expect([(left + right) / 2, (top + bottom) / 2]).toEqual([phone.width / 2, phone.height / 2]);
});

test("KIN-026: at the start, no side of the window is empty when the tree is larger", () => {
  const { x } = startAt(content(1300, 78), { x: 1000, y: 0, ...card }, computer);

  expect(1300 + x).toBeGreaterThan(computer.width - 20);
  expect(1300 + x).toBeLessThanOrEqual(computer.width);
});

test.each([
  [phone, content(1036, 262)],
  [phone, content(14_000, 7_254)],
  [computer, content(1036, 2_000)],
  [computer, content(172, 78)],
])("everyone fits into the window %o with the tree %o", (size, tree) => {
  const { k, x, y } = fitAll(tree, size);

  expect(k).toBeLessThanOrEqual(1);
  expect(x).toBeGreaterThanOrEqual(0);
  expect(y).toBeGreaterThanOrEqual(0);
  expect(tree.width * k + x).toBeLessThanOrEqual(size.width);
  expect(tree.height * k + y).toBeLessThanOrEqual(size.height);
});

describe("a card with the focus", () => {
  test("does not move the tree when it is visible already", () => {
    const view = { k: 1, x: 100, y: 100 };
    expect(showCard(view, { x: 0, y: 0, ...card }, computer)).toEqual(view);
  });

  test.each([
    { x: 4000, y: 3000 },
    { x: -4000, y: -3000 },
  ])("comes into the window from the place %o", (place) => {
    const { left, top, right, bottom } = boxOf(showCard({ k: 1, x: 0, y: 0 }, { ...place, ...card }, phone), place);

    expect(left).toBeGreaterThan(0);
    expect(top).toBeGreaterThan(0);
    expect(right).toBeLessThan(phone.width);
    expect(bottom).toBeLessThan(phone.height);
  });

  test.each([0.02, 2])("has a size in which it is whole and can be read, from the scale %d", (k) => {
    const place = { x: 1000, y: 1000 };
    const view = showCard({ k, x: 0, y: 0 }, { ...place, ...card, width: 300 }, phone);

    expect(view.k * 300).toBeLessThan(phone.width);
    expect(view.k).toBeGreaterThan(0.7);
  });
});

test("the tree can't be lost: its edge does not go further than the middle of the window", () => {
  const tree = content(1000, 500);
  expect(keepNear({ k: 1, x: 5000, y: 5000 }, tree, phone)).toEqual({ k: 1, x: 180, y: 270 });
  expect(keepNear({ k: 1, x: -5000, y: -5000 }, tree, phone)).toEqual({ k: 1, x: 180 - 1000, y: 270 - 500 });
  expect(keepNear({ k: 1, x: -200, y: 20 }, tree, phone)).toEqual({ k: 1, x: -200, y: 20 });
});

test("the visible part is in the pixels of the tree", () => {
  const part = visiblePart({ k: 0.5, x: 100, y: -50 }, { width: 400, height: 200 }, 0);
  expect(part).toEqual({ x: -200, y: 100, width: 800, height: 400 });
  expect(visiblePart({ k: 0.5, x: 100, y: -50 }, { width: 400, height: 200 }, 0.5)).toEqual({
    x: -600,
    y: -100,
    width: 1600,
    height: 800,
  });
  expect(isInside({ x: 0, y: 100, width: 10, height: 10 }, part)).toBe(true);
  expect(isInside({ x: -201, y: 100, width: 10, height: 10 }, part)).toBe(false);
});
