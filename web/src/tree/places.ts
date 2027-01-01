import type { Language } from "../languages";
import { type Family, type Links, readLinks } from "./links";
import { orderRows } from "./order";

/** All sizes are in pixels. */
export interface Sizes {
  cardWidth: number;
  cardHeight: number;
  /** From the top of one row to the top of the next one. */
  rowDistance: number;
  /** The smallest space between two partners. */
  partnerGap: number;
  /** The smallest space between two other people. */
  gap: number;
}

/** The left top corner of a card. */
export interface Place {
  x: number;
  y: number;
}

export interface Places {
  cards: Map<string, Place>;
  width: number;
  height: number;
}

const rounds = 600;
/** In these first rounds, relatives also pull each other together. */
const pullingRounds = 200;

/**
 * Calculates a place for each person (D0011). The same family always gets the same places.
 *
 * First, the people of each row get their order. Then everyone moves many times a little, until the middle of the
 * parents is above the middle of their children. The order never changes here, and no cards come too near.
 */
export function findPlaces(family: Family, sizes: Sizes, direction: Language["direction"]): Places {
  const links = readLinks(family);
  const rows = orderRows(links);
  const xs = moveTogether(links, rows, sizes);
  if (xs.size === 0) return { cards: new Map(), width: 0, height: 0 };

  const least = Math.min(...xs.values());
  // A computer can add and subtract parts of 64 without an error. So the mirror is exact.
  const round = (x: number) => Math.round((x - least) * 64) / 64;
  const width = Math.max(...[...xs.values()].map(round)) + sizes.cardWidth;
  const cards = new Map(
    [...xs].map(([id, value]) => {
      const x = round(value);
      const y = (links.rowOf.get(id) ?? 0) * sizes.rowDistance;
      return [id, { x: direction === "rtl" ? width - sizes.cardWidth - x : x, y }];
    }),
  );
  return { cards, width, height: (rows.length - 1) * sizes.rowDistance + sizes.cardHeight };
}

/** A card on its way to its place. */
interface Moving {
  x: number;
  /** The place in a row without free space. */
  offset: number;
}

function moveTogether({ rowOf, partnersOf, groups, groupOf }: Links, rows: string[][], sizes: Sizes) {
  const cards = new Map<string, Moving>();
  const neighbours: { left: Moving; right: Moving; distance: number }[] = [];
  const movingRows = rows.map((row) => {
    const moving: Moving[] = [];
    row.forEach((id, index) => {
      const before = row[index - 1] ?? "";
      const areCouple = partnersOf.get(before)?.includes(id) ?? false;
      const distance = sizes.cardWidth + (areCouple ? sizes.partnerGap : sizes.gap);
      const left = moving.at(-1);
      const offset = left ? left.offset + distance : 0;
      const right = { x: offset, offset };
      const group = groupOf.get(id);
      if (left && (areCouple || (group && group === groupOf.get(before)))) neighbours.push({ left, right, distance });
      moving.push(right);
      cards.set(id, right);
    });
    move(moving, -(moving.at(-1)?.offset ?? 0) / 2);
    return moving;
  });

  const find = (ids: string[]) => ids.flatMap((id) => cards.get(id) ?? []);
  const families = groups
    .filter(({ parents, children }) =>
      parents.every((parent) => children.every((child) => (rowOf.get(parent) ?? 0) < (rowOf.get(child) ?? 0))),
    )
    .map(({ parents, children }) => ({ parents: find(parents), children: find(children) }));

  for (let round = 0; round < rounds; round++) {
    const pull = Math.max(0, 1 - round / pullingRounds) / 4;
    if (pull > 0) {
      for (const { left, right, distance } of neighbours) {
        const space = right.x - left.x - distance;
        left.x += space * pull;
        right.x -= space * pull;
      }
    }
    for (const { parents, children } of families) {
      // Few people move more than many, and together they close the whole distance.
      const space = middle(children) - middle(parents);
      const share = space / (1 / parents.length + 1 / children.length);
      move(parents, share / parents.length);
      move(children, -share / children.length);
    }
    for (const row of movingRows) pushApart(row);
  }
  return new Map([...cards].map(([id, { x }]) => [id, x]));
}

function move(cards: Moving[], by: number) {
  for (const card of cards) card.x += by;
}

function middle(cards: Moving[]) {
  let sum = 0;
  for (const { x } of cards) sum += x;
  return sum / cards.length;
}

/** Moves the cards of a row as little as possible, so that they keep their order and no two are too near. */
function pushApart(row: Moving[]) {
  // Without the offsets, "not too near" means "not smaller than the one before". Those who break this get one middle.
  const runs: { sum: number; count: number }[] = [];
  for (const { x, offset } of row) {
    let sum = x - offset;
    let count = 1;
    for (let last = runs.at(-1); last && last.sum / last.count > sum / count; last = runs.at(-1)) {
      sum += last.sum;
      count += last.count;
      runs.pop();
    }
    runs.push({ sum, count });
  }
  let index = 0;
  for (const { sum, count } of runs) {
    for (const end = index + count; index < end; index++) {
      const card = row[index];
      if (card) card.x = sum / count + card.offset;
    }
  }
}
