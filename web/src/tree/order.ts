import type { Links, ParentGroup } from "./links";

/** People of one row who stand together: partners, or brothers and sisters without partners. */
interface Block<Member> {
  members: Member[];
  /** Partners can also stand the other way round. */
  canTurn: boolean;
}

/** A person while the best order is searched. Plain fields are much faster here than a map. */
interface Card {
  id: string;
  /** The place in the row, counted in cards from the middle of the row. */
  at: number;
  /** Everyone in a higher row to whom this person has a line. */
  up: Card[];
  /** Everyone in a lower row to whom this person has a line. */
  down: Card[];
}

type Row = Block<Card>[];

const maxStarts = 4;
const sweeps = 6;
/** More rounds take long in a wide row. The next sweep goes on where this one stopped. */
const maxImprovements = 4;
/** A crossing counts more than any length that it could save. */
const crossingCost = 1000;

/**
 * Puts the people of each row in order, so that few lines cross.
 *
 * People without partners and children come last, into the finished order of the others. So a new child
 * never changes the order of those who were there before.
 */
export function orderRows(links: Links): string[][] {
  const { people, partnersOf, childrenOf, rowOf } = links;
  const isLate = (id: string) => partnersOf.get(id)?.length === 0 && childrenOf.get(id)?.length === 0;
  const early = people.filter((id) => !isLate(id));

  const rows = Array.from({ length: Math.max(-1, ...rowOf.values()) + 1 }, (): Row => []);
  const best = bestOrder(makeCards(links, early), findBlocks(links, early), rows, rowOf);
  return addLate(links, best, people.filter(isLate));
}

function findBlocks({ rowOf, partnersOf, groupOf }: Links, people: string[]): Block<string>[] {
  const inRow = (id: string) => (partnersOf.get(id) ?? []).filter((partner) => rowOf.get(partner) === rowOf.get(id));
  // Someone with a partner in another row is not alone, and does not stand among brothers and sisters who are.
  const isAlone = (id: string) => partnersOf.get(id)?.length === 0;
  const blocks: Block<string>[] = [];
  const done = new Set<string>();
  for (const id of people) {
    if (done.has(id)) continue;
    const alone = isAlone(id);
    const group = groupOf.get(id);
    const members = alone
      ? people.filter(
          (other) =>
            other === id ||
            (group && groupOf.get(other) === group && rowOf.get(other) === rowOf.get(id) && isAlone(other)),
        )
      : standTogether(connected(id, inRow), inRow);
    for (const member of members) done.add(member);
    blocks.push({ members, canTurn: !alone });
  }
  return blocks;
}

function connected(start: string, next: (id: string) => string[]) {
  const found = new Set([start]);
  // A set also visits what is added to it during the loop.
  for (const id of found) for (const other of next(id)) found.add(other);
  return [...found].sort();
}

/** Puts people who are linked by unions in a line, with as many partners as possible next to each other. */
function standTogether(ids: string[], partnersOf: (id: string) => string[]): string[] {
  // A person with two partners stands between them, so these couples come first. The others take what is left.
  const needs = (id: string) => (partnersOf(id).length === 2 ? 0 : 1);
  const couples = ids
    .flatMap((a) => partnersOf(a).filter((b) => a < b).map((b): [string, string] => [a, b]))
    .sort((one, other) => needs(one[0]) + needs(one[1]) - needs(other[0]) - needs(other[1]));

  const lineOf = new Map(ids.map((id) => [id, [id]]));
  const join = (a: string, b: string) => {
    const left = lineOf.get(a) ?? [];
    const right = lineOf.get(b) ?? [];
    if (left === right) return;
    if (left.at(-1) !== a) left.reverse();
    if (right[0] !== b) right.reverse();
    if (left.at(-1) !== a || right[0] !== b) return;
    left.push(...right);
    for (const id of right) lineOf.set(id, left);
  };
  for (const [a, b] of couples) join(a, b);

  // Someone with more partners is in the middle of a line now. Add the other lines at the nearer end.
  const lines = [...new Set(lineOf.values())].sort((a, b) => b.length - a.length);
  let whole = lines.shift() ?? [];
  while (lines.length > 0) {
    const index = lines.findIndex((line) => line.some((id) => partnersOf(id).some((partner) => whole.includes(partner))));
    const [line = []] = lines.splice(index, 1);
    const linked = line.findIndex((id) => partnersOf(id).some((partner) => whole.includes(partner)));
    const at = whole.findIndex((id) => partnersOf(line[linked] ?? "").includes(id));
    if (linked > (line.length - 1) / 2) line.reverse();
    whole = at < (whole.length - 1) / 2 ? [...line.reverse(), ...whole] : [...whole, ...line];
  }
  return whole;
}

function makeCards({ rowOf, partnersOf, parentsOf, childrenOf }: Links, people: string[]) {
  const cards = new Map(people.map((id): [string, Card] => [id, { id, at: 0, up: [], down: [] }]));
  for (const [id, card] of cards) {
    const row = rowOf.get(id) ?? 0;
    for (const other of new Set([partnersOf, parentsOf, childrenOf].flatMap((links) => links.get(id) ?? []))) {
      const otherCard = cards.get(other);
      const otherRow = rowOf.get(other) ?? 0;
      if (otherCard && otherRow < row) card.up.push(otherCard);
      if (otherCard && otherRow > row) card.down.push(otherCard);
    }
  }
  return cards;
}

/** Tries a few first orders, makes each of them better, and takes the best one. */
function bestOrder(cards: Map<string, Card>, blocks: Block<string>[], empty: Row[], rowOf: Links["rowOf"]) {
  const all = blocks.map(({ members, canTurn }) => ({
    members: members.flatMap((id) => cards.get(id) ?? []),
    canTurn,
  }));
  let best: Block<string>[][] = empty.map(() => []);
  let bestCost = Infinity;
  const step = Math.ceil(all.length / maxStarts);
  for (let start = 0; start < all.length; start += step) {
    const rows = empty.map((): Row => []);
    for (const block of firstOrder(all, start)) {
      rows[rowOf.get(block.members[0]?.id ?? "") ?? 0]?.push({ ...block });
    }
    for (const row of rows) setPlaces(row);
    for (let sweep = 0; sweep <= sweeps; sweep++) {
      const cost = rows.reduce((sum, row) => sum + linesCost(row.flatMap(({ members }) => members), "up"), 0);
      if (cost < bestCost) {
        bestCost = cost;
        best = rows.map((row) =>
          row.map(({ members, canTurn }) => ({ members: members.map(({ id }) => id), canTurn })),
        );
      }
      const down = sweep % 2 === 0;
      for (const row of down ? rows : rows.toReversed()) {
        sortByLines(row, down ? "up" : "down");
        improveRow(row);
      }
    }
  }
  return best;
}

/** Goes from relative to relative. */
function firstOrder(blocks: Row, start: number): Row {
  const blockOf = new Map(blocks.flatMap((block) => block.members.map((card) => [card, block])));
  const seen = new Set<Block<Card>>();
  const waiting = [...blocks.slice(start), ...blocks.slice(0, start)].reverse();
  for (let block = waiting.pop(); block; block = waiting.pop()) {
    if (seen.has(block)) continue;
    seen.add(block);
    const { members } = block;
    const next = [...members.flatMap(({ up }) => up), ...members.flatMap(({ down }) => down)];
    waiting.push(...next.reverse().flatMap((card) => blockOf.get(card) ?? []));
  }
  return [...seen];
}

function setPlaces(row: Row) {
  const cards = row.flatMap(({ members }) => members);
  cards.forEach((card, index) => {
    card.at = index - (cards.length - 1) / 2;
  });
}

/** Sorts the blocks of a row by the middle of those to whom they have lines. */
function sortByLines(row: Row, side: "up" | "down") {
  const middles = new Map(
    row.map((block) => {
      const linked = block.members.flatMap((card) => card[side]);
      return [block, mean((linked.length > 0 ? linked : block.members).map(({ at }) => at))];
    }),
  );
  row.sort((a, b) => (middles.get(a) ?? 0) - (middles.get(b) ?? 0));
  setPlaces(row);
}

/** Turns blocks and swaps neighbours while this makes the lines better. */
function improveRow(row: Row) {
  /** Puts these cards from one place on, and gives the cost of their lines there. */
  const costFrom = (from: number, cards: Card[]) => {
    cards.forEach((card, index) => {
      card.at = from + index;
    });
    return linesCost(cards, "up") + linesCost(cards, "down");
  };

  let better = true;
  for (let round = 0; better && round < maxImprovements; round++) {
    better = false;
    let from = row[0]?.members[0]?.at ?? 0;
    for (const [index, block] of row.entries()) {
      if (block.canTurn) {
        const turned = block.members.toReversed();
        if (costFrom(from, turned) < costFrom(from, block.members)) {
          costFrom(from, turned);
          block.members = turned;
          better = true;
        }
      }
      const right = row[index + 1];
      if (right) {
        const swapped = [...right.members, ...block.members];
        const now = [...block.members, ...right.members];
        if (costFrom(from, swapped) < costFrom(from, now)) {
          costFrom(from, swapped);
          row[index] = right;
          row[index + 1] = block;
          better = true;
        }
      }
      from += row[index]?.members.length ?? 0;
    }
  }
}

/** The length of the lines on one side, and the crossings between them. The cards are in order from left to right. */
function linesCost(cards: Card[], side: "up" | "down") {
  const starts: number[] = [];
  const ends: number[] = [];
  let cost = 0;
  for (const card of cards) {
    for (const { at: end } of card[side]) {
      cost += Math.abs(card.at - end);
      for (let line = 0; line < ends.length; line++) {
        if ((ends[line] ?? 0) > end && (starts[line] ?? 0) < card.at) cost += crossingCost;
      }
      starts.push(card.at);
      ends.push(end);
    }
  }
  return cost;
}

/**
 * Puts the people without partners and children into the rows. They stand next to their brothers and sisters without
 * partners. If there are none, they stand where they cross the fewest lines, as near as possible to the others.
 */
function addLate({ rowOf, groupOf }: Links, rows: Block<string>[][], late: string[]): string[][] {
  // These places come from the finished order alone. So a late person never changes the place of another one.
  const places = new Map(
    rows.flatMap((row) => {
      const ids = row.flatMap(({ members }) => members);
      return ids.map((id, index): [string, number] => [id, index - (ids.length - 1) / 2]);
    }),
  );
  const middleOf = (group: ParentGroup | undefined) =>
    group && mean(group.parents.map((parent) => places.get(parent) ?? 0));

  return rows.map((row, rowNumber) => {
    const groups = new Map<ParentGroup | string, string[]>();
    for (const id of late.filter((id) => rowOf.get(id) === rowNumber)) {
      const key = groupOf.get(id) ?? id;
      groups.set(key, [...(groups.get(key) ?? []), id]);
    }

    const whole = row.map(({ members, canTurn }) => {
      const group = groupOf.get(members[0] ?? "");
      if (canTurn || !group) return members;
      const others = groups.get(group) ?? [];
      groups.delete(group);
      return [...members, ...others].sort();
    });

    const standing = row.flatMap(({ members }, block) =>
      members.map((id) => ({ block, group: groupOf.get(id), middle: middleOf(groupOf.get(id)) })),
    );
    const slots = Array.from({ length: row.length + 1 }, (): string[] => []);
    const sorted = [...groups]
      .map(([key, ids]) => {
        const group = typeof key === "string" ? undefined : key;
        // The parents decide between two groups with the same middle. The IDs of the children must not.
        return { ids, group, middle: middleOf(group) ?? Infinity, name: group?.parents.join(" ") ?? "" };
      })
      .sort((a, b) => (a.middle === b.middle ? (a.name < b.name ? -1 : 1) : a.middle < b.middle ? -1 : 1));
    for (const { ids, group, middle } of sorted) {
      const costs = slots.map((_, slot) => {
        const before = standing.filter(({ block }) => block < slot).length;
        let cost = 0;
        let nearest = Infinity;
        standing.forEach((other, index) => {
          const parents = other.middle ?? middle;
          if (index < before ? parents > middle : parents < middle) cost += crossingCost;
          if (group && other.group === group) nearest = Math.min(nearest, Math.abs(index + 0.5 - before));
        });
        return cost + (nearest === Infinity ? 0 : nearest);
      });
      slots[costs.indexOf(Math.min(...costs))]?.push(...ids);
    }
    return slots.flatMap((ids, slot) => [...ids, ...(whole[slot] ?? [])]);
  });
}

function mean(values: number[]) {
  return values.reduce((sum, value) => sum + value, 0) / values.length;
}
