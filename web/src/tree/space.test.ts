import { describe, expect, test } from "vitest";

import { findLevels, lineDistance, makeTaker } from "./space";

const card = { from: 0, to: 100 };

describe("a line that goes up or down", () => {
  test("gets the nearest free place when another line is there already", () => {
    const take = makeTaker([]);

    expect(take({ owner: "Ada", x: 50, range: card, spaces: [0] })).toBe(50);
    expect(Math.abs(take({ owner: "Boris", x: 50, range: card, spaces: [0] }) - 50)).toBe(lineDistance);
  });

  test("can have the same place as a line of the same owner, or as a line in another space", () => {
    const take = makeTaker([]);
    take({ owner: "Ada", x: 50, range: card, spaces: [0] });

    expect(take({ owner: "Ada", x: 50, range: card, spaces: [0] })).toBe(50);
    expect(take({ owner: "Boris", x: 50, range: card, spaces: [1] })).toBe(50);
  });

  test("still has its own place when a card has very many lines", () => {
    const take = makeTaker([]);
    const xs = Array.from({ length: 40 }, (_, index) =>
      take({ owner: String(index), x: 50, range: card, spaces: [0] }),
    );

    expect(new Set(xs).size).toBe(40);
    expect(xs.every((x) => x >= card.from && x <= card.to)).toBe(true);
  });

  test("goes around the walls of a row", () => {
    const take = makeTaker([[], [card]]);
    const range = { from: -Infinity, to: Infinity };

    const x = take({ owner: "Ada", x: 60, range, spaces: [0, 1], row: 1 });

    expect(x).toBeGreaterThanOrEqual(card.to + lineDistance);
  });
});

describe("crossbars", () => {
  const crossbar = (above: number[], below: number[]) => ({ above: new Set(above), below: new Set(below) });

  test("have one level when they are beside each other, and two when they would lie on each other", () => {
    expect(findLevels([crossbar([10], [0, 20]), crossbar([60], [50, 70])])).toEqual([0, 0]);

    const levels = findLevels([crossbar([10], [0, 40]), crossbar([50], [30, 70])]);
    expect(new Set(levels).size).toBe(2);
  });

  test("have the order with fewer crossings", () => {
    // The second one is inside the first one. It is on the side where its own lines go.
    expect(findLevels([crossbar([0], [100]), crossbar([40, 60], [])])).toEqual([1, 0]);
    expect(findLevels([crossbar([0], [100]), crossbar([], [40, 60])])).toEqual([0, 1]);
  });
});
