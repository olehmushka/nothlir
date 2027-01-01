import { describe, expect, test } from "vitest";

import { families } from "./families";
import { family } from "./families/family";
import { type ChildLine, findLines, type Lines, type Point } from "./lines";
import type { Family } from "./links";
import { findPlaces, type Places, type Sizes } from "./places";

const sizes: Sizes = { cardWidth: 172, cardHeight: 78, rowDistance: 184, partnerGap: 28, gap: 40 };

/** Small families with links that the example families do not have. */
const unusual = {
  noCouple: family({ 0: ["Ada", "Boris"], 1: ["Cyril", "Dora"] }, [], [{ of: ["Ada", "Boris"], are: ["Cyril", "Dora"] }]),
  partnerBelowWithChildren: family(
    { 0: ["Ada", "Boris", "Cyril"], 1: ["Dora", "Emil"], 2: ["Flora"] },
    [["Ada", "Dora"]],
    [
      { of: ["Boris"], are: ["Dora"] },
      { of: ["Cyril"], are: ["Emil"] },
      { of: ["Ada", "Dora"], are: ["Flora", "Emil"] },
    ],
  ),
  childFarBelow: family(
    { 0: ["Ada", "Boris"], 1: ["Cyril", "Dora", "Emil"], 2: ["Flora"], 3: ["Gustav"] },
    [["Ada", "Boris"]],
    [
      { of: ["Ada", "Boris"], are: ["Cyril", "Dora", "Emil", "Gustav"] },
      { of: ["Dora"], are: ["Flora"] },
      { of: ["Flora"], are: ["Gustav"], kind: "adoptive" },
    ],
  ),
  childAbove: family(
    { 0: ["Ada"], 1: ["Boris"], 2: ["Cyril"] },
    [],
    [
      { of: ["Ada"], are: ["Boris"] },
      { of: ["Boris"], are: ["Cyril"] },
      { of: ["Cyril"], are: ["Ada"], kind: "adoptive" },
    ],
  ),
  everyoneTogether: family(
    { 0: ["Ada", "Boris", "Cyril", "Dora", "Emil"], 1: ["Flora"] },
    [
      ["Ada", "Boris"],
      ["Ada", "Cyril"],
      ["Ada", "Dora"],
      ["Ada", "Emil"],
      ["Boris", "Cyril"],
      ["Boris", "Emil"],
      ["Dora", "Emil"],
    ],
    [{ of: ["Ada", "Boris", "Cyril", "Dora", "Emil"], are: ["Flora"], kind: "foster" }],
  ),
};

const examples = Object.entries({ ...families, ...unusual });

function draw(shown: Family) {
  const places = findPlaces(shown, sizes, "ltr");
  return { places, lines: findLines(shown, places, sizes, "ltr") };
}

function corner(places: Places, id: string) {
  const found = places.cards.get(id);
  if (!found) throw new Error(`${id} has no place`);
  return found;
}

function coupleOf(lines: Lines, a: string, b: string) {
  const found = lines.couples.find(({ partners }) => partners.includes(a) && partners.includes(b));
  if (!found) throw new Error(`${a} and ${b} have no line`);
  return found;
}

/** The parents at the other end of each line to this child. */
function parentsOf(lines: Lines, child: string) {
  return lines.children
    .filter((line) => line.child === child)
    .map(({ parents }) => parents.join("+"))
    .sort();
}

interface Piece {
  owner: string;
  from: Point;
  to: Point;
}

/** Every straight piece of every line. Lines with the same owner may lie on each other. */
function piecesOf({ couples, children }: Lines): Piece[] {
  const pieces = (owner: string, path: Point[]) =>
    path.slice(1).map((to, index) => ({ owner, from: path[index] ?? to, to }));
  return [
    ...couples.flatMap(({ partners, path }) => pieces([...partners].sort().join("+"), path)),
    ...children.flatMap(({ parents, paths }) => paths.flatMap((path) => pieces([...parents].sort().join("+"), path))),
  ];
}

function span(a: number, b: number): [number, number] {
  return a < b ? [a, b] : [b, a];
}

/** How much two spans have in common. Zero means that they touch, and less means that they do not. */
function common([a, b]: [number, number], [c, d]: [number, number]) {
  return Math.min(b, d) - Math.max(a, c);
}

function throughCards(places: Places, lines: Lines) {
  return piecesOf(lines).flatMap(({ owner, from, to }) =>
    [...places.cards]
      .filter(
        ([, { x, y }]) =>
          common(span(from.x, to.x), [x, x + sizes.cardWidth]) >= 0 &&
          common(span(from.y, to.y), [y, y + sizes.cardHeight]) >= 0 &&
          // A line may end on the edge of a card, but may not go along it.
          !(from.x === to.x && common(span(from.y, to.y), [y, y + sizes.cardHeight]) === 0) &&
          !(from.y === to.y && common(span(from.x, to.x), [x, x + sizes.cardWidth]) === 0),
      )
      .map(([id]) => `${owner} through ${id}`),
  );
}

function onEachOther(lines: Lines) {
  const pieces = piecesOf(lines);
  return pieces.flatMap((one, index) =>
    pieces
      .slice(index + 1)
      .filter((other) => {
        if (one.owner === other.owner) return false;
        const sideways = common(span(one.from.x, one.to.x), span(other.from.x, other.to.x));
        const upright = common(span(one.from.y, one.to.y), span(other.from.y, other.to.y));
        const bothSideways = one.from.y === one.to.y && other.from.y === other.to.y;
        const bothUpright = one.from.x === one.to.x && other.from.x === other.to.x;
        return (bothSideways || bothUpright) && sideways >= 0 && upright >= 0;
      })
      .map((other) => `${one.owner} on ${other.owner}`),
  );
}

test("ONT-027: five couples have a line, and each child has a line to the right couple", () => {
  const { lines } = draw(families.twoFamilies);

  expect(lines.couples).toHaveLength(5);
  expect(new Set(lines.couples.map(({ couple }) => couple)).size).toBe(5);
  expect(lines.children).toHaveLength(4);
  for (const [child, a, b] of [
    ["Ann", "Alice", "Bob"],
    ["Chen", "Alice", "Bob"],
    ["Antony", "Elizabeth", "Kevin"],
    ["Nicole", "Elizabeth", "Kevin"],
  ] as const) {
    expect(parentsOf(lines, child)).toEqual([`${a}+${b}`]);
    expect(lines.children.find((line) => line.child === child)?.couple).toBe(coupleOf(lines, a, b).couple);
  }
});

test("KIN-022: the children of Ann and Antony and those of Ann and David start at different couples", () => {
  const { lines } = draw(families.twoFamiliesWithChildren);
  const line = (child: string) => lines.children.find((each) => each.child === child);

  expect(line("Leo")?.couple).toBe(coupleOf(lines, "Ann", "Antony").couple);
  expect(line("Omar")?.couple).toBe(coupleOf(lines, "Ann", "David").couple);
  expect(line("Ruth")?.couple).toBe(coupleOf(lines, "Ann", "David").couple);
  expect(line("Leo")?.paths[0]?.[0]).not.toEqual(line("Omar")?.paths[0]?.[0]);
  expect(line("Ruth")?.paths[0]?.[0]).toEqual(line("Omar")?.paths[0]?.[0]);
});

test("KIN-020: Nicole has a line to Chen and a line to her parents", () => {
  const { lines } = draw(families.twoFamilies);

  expect(lines.couples.filter(({ partners }) => partners.includes("Nicole")).map(({ partners }) => partners)).toEqual([
    ["Chen", "Nicole"],
  ]);
  expect(parentsOf(lines, "Nicole")).toEqual(["Elizabeth+Kevin"]);
});

describe("ONT-020: a child has one line for each pair of parents", () => {
  const linesTo = (child: string, couples: [string, string][], children: Parameters<typeof family>[2]) =>
    parentsOf(draw(family({ 0: ["Ada", "Boris", "Cyril", "Dora"], 1: [child] }, couples, children)).lines, child);

  test("with birth and adoptive parents, there are two", () => {
    expect(parentsOf(draw(families.adoptedChild).lines, "Lena")).toEqual(["Julia+Karl", "Norbert+Olena"]);
  });

  test("with one known parent, there is one, and it belongs to no couple", () => {
    const { lines } = draw(families.brothersAndSisters);

    expect(parentsOf(lines, "Hugo")).toEqual(["Clara"]);
    expect(lines.children.find(({ child }) => child === "Hugo")?.couple).toBeUndefined();
  });

  test("parents who are no couple have one line with a path from each of them", () => {
    const { lines } = draw(unusual.noCouple);

    expect(lines.couples).toEqual([]);
    expect(parentsOf(lines, "Cyril")).toEqual(["Ada+Boris"]);
    expect(lines.children[0]?.paths).toHaveLength(2);
  });

  test("two kinds of link to the same parents make one line", () => {
    expect(
      linesTo("Emil", [["Ada", "Boris"]], [
        { of: ["Ada", "Boris"], are: ["Emil"] },
        { of: ["Boris"], are: ["Emil"], kind: "genetic" },
      ]),
    ).toEqual(["Ada+Boris"]);
  });

  test("a step parent is in a pair with the partner who is a parent too", () => {
    expect(
      linesTo(
        "Emil",
        [
          ["Ada", "Cyril"],
          ["Boris", "Dora"],
        ],
        [
          { of: ["Ada", "Boris"], are: ["Emil"] },
          { of: ["Cyril", "Dora"], are: ["Emil"], kind: "step" },
        ],
      ),
    ).toEqual(["Ada+Boris", "Ada+Cyril", "Boris+Dora"]);
  });

  test("one known parent and a partner who adopted the child are one pair", () => {
    expect(
      linesTo("Emil", [["Ada", "Boris"]], [
        { of: ["Ada"], are: ["Emil"] },
        { of: ["Boris"], are: ["Emil"], kind: "adoptive" },
      ]),
    ).toEqual(["Ada+Boris"]);
  });
});

test("the line of partners who do not stand next to each other goes below the cards between them", () => {
  const { places, lines } = draw(families.fourPartners);
  const bottom = corner(places, "Mark").y + sizes.cardHeight;
  const below = lines.couples.filter(({ path }) => path.some(({ y }) => y > bottom));

  // Five couples of six people who stand in one line. Only two can stand next to Mark.
  expect(below).toHaveLength(2);
  for (const { path } of below) {
    expect(path).toHaveLength(4);
    expect([path[0]?.y, path[3]?.y]).toEqual([bottom, bottom]);
  }
});

describe.each(examples)("in the family %s", (_, shown) => {
  const { places, lines } = draw(shown);

  test("no line goes through a card", () => {
    expect(throughCards(places, lines)).toEqual([]);
  });

  test("lines of two different couples never lie on each other", () => {
    expect(onEachOther(lines)).toEqual([]);
  });

  test("each couple has one line, and each parent and child are at the two ends of a line", () => {
    expect(lines.couples.map(({ partners }) => [...partners].sort().join("+")).sort()).toEqual(
      shown.unions.map(({ partnerIds }) => [...partnerIds].sort().join("+")).sort(),
    );
    const linked = (line: ChildLine) => line.parents.map((parent) => `${parent}>${line.child}`);
    expect([...new Set(lines.children.flatMap(linked))].sort()).toEqual(
      [...new Set(shown.parentages.map(({ parentId, childId }) => `${parentId}>${childId}`))].sort(),
    );
  });

  test("every line goes only sideways or up and down, and ends at the cards", () => {
    for (const { from, to } of piecesOf(lines)) expect(from.x === to.x || from.y === to.y).toBe(true);

    const isOnEdge = (id: string, point: Point | undefined) => {
      const { x, y } = corner(places, id);
      if (!point) return false;
      const isBeside = point.x === x || point.x === x + sizes.cardWidth;
      const isAboveOrBelow = point.y === y || point.y === y + sizes.cardHeight;
      return (
        common([point.x, point.x], [x, x + sizes.cardWidth]) >= 0 &&
        common([point.y, point.y], [y, y + sizes.cardHeight]) >= 0 &&
        (isBeside || isAboveOrBelow)
      );
    };
    for (const { partners, path } of lines.couples) {
      expect(partners.every((id) => isOnEdge(id, path[0]) || isOnEdge(id, path.at(-1)))).toBe(true);
    }
    for (const { child, couple, parents, paths } of lines.children) {
      expect(paths.every((path) => isOnEdge(child, path.at(-1)))).toBe(true);
      if (couple === undefined) {
        expect(parents.every((id, index) => isOnEdge(id, paths[index]?.[0]))).toBe(true);
      }
    }
  });

  test("the line to the children starts in the middle of the line of the couple", () => {
    for (const { couple, paths } of lines.children) {
      if (couple === undefined) continue;
      const path = lines.couples.find((line) => line.couple === couple)?.path ?? [];
      const start = paths[0]?.[0];
      // The last sideways piece is the one between the two partners.
      const piece = piecesOf({ couples: [{ couple, partners: ["", ""], path }], children: [] }).findLast(
        ({ from, to }) => from.y === to.y,
      );
      if (!piece || !start) continue;
      expect(start.y).toBe(piece.from.y);
      // Another line can be there already. Then it starts a little beside the middle.
      expect(Math.abs(start.x - (piece.from.x + piece.to.x) / 2)).toBeLessThanOrEqual(24);
    }
  });

  test("KIN-025: from right to left, the lines are the exact mirror", () => {
    const mirrored = findLines(shown, findPlaces(shown, sizes, "rtl"), sizes, "rtl");
    const mirror = (path: Point[]) => path.map(({ x, y }) => ({ x: places.width - x, y }));

    expect(mirrored).toEqual({
      couples: lines.couples.map((line) => ({ ...line, path: mirror(line.path) })),
      children: lines.children.map((line) => ({ ...line, paths: line.paths.map(mirror) })),
    });
  });

  test("the order in the answer of the server changes nothing", () => {
    const reversed: Family = {
      people: shown.people.toReversed(),
      parentages: shown.parentages.toReversed(),
      unions: shown.unions.map(({ id, partnerIds }) => ({ id, partnerIds: partnerIds.toReversed() })).toReversed(),
    };

    expect(draw(reversed).lines).toEqual(lines);
  });
});

test("a family without people has no lines", () => {
  expect(draw({ people: [], parentages: [], unions: [] }).lines).toEqual({ couples: [], children: [] });
});
