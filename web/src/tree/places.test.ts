import { describe, expect, test } from "vitest";

import { families } from "./families";
import { family } from "./families/family";
import type { Family } from "./links";
import { findPlaces, type Places, type Sizes } from "./places";

const sizes: Sizes = { cardWidth: 172, cardHeight: 78, rowDistance: 184, partnerGap: 28, gap: 40 };

const examples = Object.entries(families);

function placesOf(shown: Family) {
  return findPlaces(shown, sizes, "ltr");
}

function place(places: Places, id: string) {
  const found = places.cards.get(id);
  if (!found) throw new Error(`${id} has no place`);
  return found;
}

/** The people of one row, in the order of the page. */
function row(shown: Family, places: Places, generation: number) {
  return shown.people
    .filter((person) => person.generation === generation)
    .map(({ id }) => id)
    .sort((a, b) => place(places, a).x - place(places, b).x);
}

function generationsOf(shown: Family) {
  return [...new Set(shown.people.map(({ generation }) => generation))].sort((a, b) => a - b);
}

function touchingCards({ cards }: Places) {
  const all = [...cards];
  return all.flatMap(([a, first], index) =>
    all
      .slice(index + 1)
      .filter(
        ([, second]) =>
          Math.abs(first.x - second.x) <= sizes.cardWidth && Math.abs(first.y - second.y) <= sizes.cardHeight,
      )
      .map(([b]) => [a, b]),
  );
}

/** How far the middle of the parents is from the middle of their children. */
function distance(places: Places, parents: string[], children: string[]) {
  const middle = (ids: string[]) => ids.reduce((sum, id) => sum + place(places, id).x, 0) / ids.length;
  return Math.abs(middle(parents) - middle(children));
}

function withChild(shown: Family, id: string, generation: number, parentIds: string[]): Family {
  return {
    ...shown,
    people: [...shown.people, { id, generation }],
    parentages: [
      ...shown.parentages,
      ...parentIds.map((parentId) => ({ id: `${parentId}>${id}`, kind: "birth" as const, parentId, childId: id })),
    ],
  };
}

test("KIN-020, ONT-027: the nine people have nine places", () => {
  const { cards } = placesOf(families.twoFamilies);

  expect(cards.size).toBe(9);
  expect(new Set([...cards.values()].map(({ x, y }) => `${String(x)} ${String(y)}`)).size).toBe(9);
});

describe.each(examples)("in the family %s", (_, shown) => {
  const places = placesOf(shown);

  test("KIN-020: each person has one place, and no two cards touch", () => {
    expect([...places.cards.keys()].sort()).toEqual(shown.people.map(({ id }) => id).sort());
    expect(touchingCards(places)).toEqual([]);
  });

  test("KIN-029: a generation has one height, and a higher generation is higher on the page", () => {
    const heights = generationsOf(shown).map((generation) => {
      const ys = new Set(row(shown, places, generation).map((id) => place(places, id).y));
      expect(ys.size).toBe(1);
      return [...ys][0] ?? NaN;
    });

    expect(heights).toEqual(heights.map((_, index) => index * sizes.rowDistance));
  });

  test("the picture starts at zero and has the size of all cards", () => {
    const all = [...places.cards.values()];

    expect(Math.min(...all.map(({ x }) => x))).toBe(0);
    expect(Math.max(...all.map(({ x }) => x))).toBe(places.width - sizes.cardWidth);
    expect(Math.max(...all.map(({ y }) => y))).toBe(places.height - sizes.cardHeight);
  });

  test("KIN-025: from right to left, the picture is the exact mirror", () => {
    const mirrored = findPlaces(shown, sizes, "rtl");

    expect([mirrored.width, mirrored.height]).toEqual([places.width, places.height]);
    for (const [id, { x, y }] of places.cards) {
      expect(mirrored.cards.get(id)).toEqual({ x: places.width - sizes.cardWidth - x, y });
    }
  });

  test("the order in the answer of the server changes nothing", () => {
    const reversed: Family = {
      people: shown.people.toReversed(),
      parentages: shown.parentages.toReversed(),
      unions: shown.unions.map(({ id, partnerIds }) => ({ id, partnerIds: partnerIds.toReversed() })).toReversed(),
    };

    expect(placesOf(reversed)).toEqual(places);
  });
});

test.each([families.twoFamilies, families.twoFamiliesWithChildren])(
  "KIN-022: Ann stands between Antony and David",
  (shown) => {
    const order = row(shown, placesOf(shown), 0);
    const ann = order.indexOf("Ann");

    expect([order[ann - 1], order[ann + 1]].sort()).toEqual(["Antony", "David"]);
  },
);

test("KIN-022: the children of Ann stand on the side of their father", () => {
  const shown = families.twoFamiliesWithChildren;
  const places = placesOf(shown);
  const side = (a: string, b: string) => Math.sign(place(places, a).x - place(places, b).x);

  expect(side("Leo", "Omar")).toBe(side("Antony", "David"));
  expect(side("Leo", "Ruth")).toBe(side("Antony", "David"));
});

test("partners of one row stand next to each other when nobody has more than two", () => {
  const others = ["fourPartners", "partnerInAnotherRow"];
  for (const [, shown] of examples.filter(([name]) => !others.includes(name))) {
    const places = placesOf(shown);
    for (const { partnerIds } of shown.unions) {
      const [a = "", b = ""] = partnerIds;
      const order = row(shown, places, shown.people.find(({ id }) => id === a)?.generation ?? NaN);
      expect(Math.abs(order.indexOf(a) - order.indexOf(b)), `${a} and ${b}`).toBe(1);
    }
  }
});

test("with four partners, two stand next to the person, and Rita stands between her two", () => {
  const order = row(families.fourPartners, placesOf(families.fourPartners), 0);
  const nextTo = (id: string) => [order[order.indexOf(id) - 1], order[order.indexOf(id) + 1]];

  expect(nextTo("Rita").sort()).toEqual(["Mark", "Simon"]);
  expect(nextTo("Mark").every((id) => id !== undefined)).toBe(true);
});

test.each([
  { shown: families.brothersAndSisters, alone: ["Anton", "Clara", "Eva"] },
  { shown: families.partnerInAnotherRow, alone: ["Roman", "Taras", "Ulas"] },
])("brothers and sisters without partners stand next to each other: $alone", ({ shown, alone }) => {
  const order = row(shown, placesOf(shown), 0);
  const first = Math.min(...alone.map((id) => order.indexOf(id)));

  expect(order.slice(first, first + alone.length).sort()).toEqual(alone);
});

test("the middle of two parents is above their only child", () => {
  const small = family({ 0: ["Ada", "Boris"], 1: ["Cyril"] }, [["Ada", "Boris"]], [{ of: ["Ada", "Boris"], are: ["Cyril"] }]);
  expect(distance(placesOf(small), ["Ada", "Boris"], ["Cyril"])).toBeLessThan(0.5);

  const places = placesOf(families.oneChild);
  expect(distance(places, ["Dina", "Emil"], ["Hana"])).toBeLessThan(0.5);
  expect(distance(places, ["Flora", "Gustav"], ["Ivo"])).toBeLessThan(0.5);
  expect(distance(places, ["Hana", "Ivo"], ["Jonas"])).toBeLessThan(0.5);
});

test.each([
  ["first", families.twoFamilies],
  ["next", families.twoFamiliesWithChildren],
])("when the %s child is added to Ann and David, every row keeps its order", (_, shown) => {
  const before = placesOf(shown);

  // The ID decides the place among the brothers and sisters, so try one at each end.
  for (const child of ["Aaron", "Zoe"]) {
    const larger = withChild(shown, child, 1, ["Ann", "David"]);
    const after = placesOf(larger);
    for (const generation of generationsOf(shown)) {
      expect(row(larger, after, generation).filter((id) => id !== child)).toEqual(row(shown, before, generation));
    }
  }
});

test.each(examples)("in the family %s, a new child of any couple changes the order of nobody else", (_, shown) => {
  const before = placesOf(shown);
  const generationOf = new Map(shown.people.map(({ id, generation }) => [id, generation]));

  // In the large family, a few couples are enough.
  const step = Math.ceil(shown.unions.length / 20);
  for (const { partnerIds } of shown.unions.filter((_, index) => index % step === 0)) {
    const generation = Math.max(...partnerIds.map((id) => generationOf.get(id) ?? NaN)) + 1;
    for (const child of ["Aaron", "Zoe"]) {
      const after = placesOf(withChild(shown, child, generation, partnerIds));
      for (const each of generationsOf(shown)) {
        expect(row(shown, after, each)).toEqual(row(shown, before, each));
      }
    }
  }
});

test("a new child does not swap two families whose parents have the same middle", () => {
  const shown = family(
    { 0: ["Mark", "Nora", "Olga"], 1: ["Bruno", "Cora", "Dora"] },
    [
      ["Mark", "Nora"],
      ["Mark", "Olga"],
    ],
    [
      { of: ["Mark"], are: ["Bruno"] },
      { of: ["Nora", "Olga"], are: ["Cora"] },
      { of: ["Mark", "Nora", "Olga"], are: ["Dora"], kind: "foster" },
    ],
  );
  const before = placesOf(shown);

  for (const parents of [["Mark"], ["Nora", "Olga"]]) {
    const after = placesOf(withChild(shown, "Aaron", 1, parents));
    expect(row(shown, after, 1)).toEqual(row(shown, before, 1));
  }
});

test("300 people of a family where relatives marry take less than 100 milliseconds", () => {
  const shown = families.relativesMarry;
  expect(shown.people).toHaveLength(300);

  // The best of a few runs does not depend on what else the computer does at this moment.
  const times = Array.from({ length: 5 }, () => {
    const start = performance.now();
    placesOf(shown);
    return performance.now() - start;
  });

  expect(Math.min(...times)).toBeLessThan(100);
});

test("a family without people has an empty picture", () => {
  expect(placesOf({ people: [], parentages: [], unions: [] })).toEqual({ cards: new Map(), width: 0, height: 0 });
});
