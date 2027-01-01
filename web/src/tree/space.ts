/** The space for lines. Space number 0 is below row 0, and so on. */

/** Lines that go up and down keep this distance in pixels, when there is enough space. */
export const lineDistance = 8;

interface Range {
  from: number;
  to: number;
}

/** A place for a line that goes up or down. */
interface Wish {
  /** Only lines of the same owner may lie on each other. */
  owner: string;
  /** The best place. The line gets the nearest free one. */
  x: number;
  range: Range;
  spaces: number[];
  /** The row that the line goes through, if there is one. */
  row?: number;
}

/**
 * Gives each line that goes up or down its own place. So two of them never lie on each other, whatever their heights
 * are. The walls are the parts of each row where no line can go through.
 */
export function makeTaker(walls: Range[][]) {
  const taken = new Map<number, { owner: string; x: number }[]>();

  const isFree = (x: number, distance: number, { owner, spaces, row }: Wish) =>
    spaces.every((space) =>
      (taken.get(space) ?? []).every((other) => other.owner === owner || Math.abs(other.x - x) >= distance),
    ) &&
    (row === undefined || (walls[row] ?? []).every(({ from, to }) => x <= from - distance || x >= to + distance));

  return (wish: Wish): number => {
    const { from, to } = wish.range;
    const farthest = Math.max(wish.x - from, to - wish.x);
    // When a card has too many lines, they come nearer to each other.
    for (let distance = lineDistance; ; distance /= 2) {
      for (let away = 0; away <= farthest; away += distance) {
        for (const x of [wish.x - away, wish.x + away]) {
          if (x < from || x > to || !isFree(x, distance, wish)) continue;
          for (const space of wish.spaces) {
            taken.set(space, [...(taken.get(space) ?? []), { owner: wish.owner, x }]);
          }
          return x;
        }
      }
    }
  };
}

/** The part of a line in one space. It goes sideways between all places where the line comes from above or below. */
export interface Crossbar {
  above: Set<number>;
  below: Set<number>;
}

/**
 * Gives each crossbar a level, from 0 at the top, so that few lines cross. Two crossbars that would lie on each other
 * get different levels.
 */
export function findLevels(crossbars: Crossbar[]): number[] {
  const all = crossbars.map(({ above, below }, index) => {
    const xs = [...above, ...below];
    return { index, above, below, from: Math.min(...xs), to: Math.max(...xs) };
  });
  type Bar = (typeof all)[number];

  const inside = (xs: Set<number>, { from, to }: Bar) => [...xs].filter((x) => x > from && x < to).length;
  const crossings = (upper: Bar, lower: Bar) => inside(lower.above, upper) + inside(upper.below, lower);

  const order: Bar[] = [];
  for (const bar of all.toSorted((a, b) => a.from - b.from || a.to - b.to)) {
    // At the top, the new one is above all others. Each step down changes its order with one of them.
    let cost = 0;
    let best = { cost, at: 0 };
    order.forEach((other, index) => {
      cost += crossings(other, bar) - crossings(bar, other);
      if (cost < best.cost) best = { cost, at: index + 1 };
    });
    order.splice(best.at, 0, bar);
  }

  const levels = crossbars.map(() => 0);
  order.forEach((bar, at) => {
    const touching = order
      .slice(0, at)
      .filter(({ from, to }) => from < bar.to + lineDistance && to > bar.from - lineDistance);
    levels[bar.index] = Math.max(-1, ...touching.map(({ index }) => levels[index] ?? 0)) + 1;
  });
  return levels;
}
