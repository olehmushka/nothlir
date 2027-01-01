import type { Language } from "../languages";
import { type Family, type Links, readLinks } from "./links";
import { findParentGroups } from "./parents";
import type { Places, Sizes } from "./places";
import { type Crossbar, findLevels, lineDistance, makeTaker } from "./space";

export interface Point {
  x: number;
  y: number;
}

/** The line between two partners. */
export interface CoupleLine {
  /** Each couple has its own number, from 0. The page gives a colour to it. */
  couple: number;
  partners: [string, string];
  path: Point[];
}

/** The line from one child to one pair of parents. */
export interface ChildLine {
  /** The number of the couple. It is undefined for one known parent, and for parents who are no couple. */
  couple: number | undefined;
  parents: string[];
  child: string;
  /** One path from the middle of the couple to the child. When there is no couple, there is one path from each parent. */
  paths: Point[][];
}

export interface Lines {
  couples: CoupleLine[];
  children: ChildLine[];
}

interface Card {
  id: string;
  row: number;
  left: number;
  right: number;
  top: number;
  bottom: number;
}

/** The point where a line leaves or reaches a card, and the space that it is in. Space 0 is below row 0. */
interface Port extends Point {
  space: number;
  side: "top" | "bottom";
}

/** One line on its way through the spaces. Lines to brothers and sisters share it. */
interface Route {
  owner: string;
  isCouple: boolean;
  /** Where the line goes through a row, by the number of the row. */
  passages: Map<number, number>;
  crossbars: Map<number, Crossbar>;
  /** The height of each crossbar, by the number of the space. */
  heights: Map<number, number>;
}

interface Couple {
  number: number;
  partners: [string, string];
  /** The higher one or the left one comes first. */
  cards: [Card, Card];
  areNeighbours: boolean;
  route: Route;
}

/**
 * Calculates the lines between the cards (D0011). The same family always gets the same lines.
 *
 * Lines go sideways only between two rows. Each line that goes up or down gets its own place from left to right, and
 * then each part that goes sideways gets its own height. So lines of two different couples can cross, but never lie on
 * each other.
 */
export function findLines(family: Family, places: Places, sizes: Sizes, direction: Language["direction"]): Lines {
  // Everything is calculated from left to right. The mirror comes at the end.
  const mirror = (x: number) => (direction === "rtl" ? places.width - x : x);
  const links = readLinks(family);
  const cards = readCards(places, sizes, mirror);
  const couples = findCouples(family, cards);
  const groups = findParentGroups(links, family.parentages).map(({ parents, children }) => {
    const owner = parents.join(" ");
    return { parents, children, couple: couples.get(owner), route: makeRoute(owner, false) };
  });

  const take = makeTaker(findWalls(cards, couples.values()));
  const middleOf = (couple: Couple) => (couple.cards[0].right + couple.cards[1].left) / 2;
  // The middle between two neighbours can't move, so these come first.
  for (const { couple } of groups) {
    if (!couple?.areNeighbours) continue;
    const x = middleOf(couple);
    take({ owner: couple.route.owner, x, range: { from: x, to: x }, spaces: [couple.cards[0].row] });
  }

  const ports = makePorts(take, [
    ...[...couples.values()].flatMap(({ areNeighbours, cards: [a, b], route }) =>
      areNeighbours ? [] : [leaving(a, route, [b]), reaching(b, a.row, route, [a])],
    ),
    ...groups.flatMap(({ parents, children, couple, route }) => {
      const from = find(cards, parents);
      const to = find(cards, children);
      const space = couple ? startSpace(couple) : Math.min(...from.map(({ row }) => row));
      return [
        ...(couple ? [] : from.map((card) => leaving(card, route, to))),
        ...to.map((card) => reaching(card, space, route, from)),
      ];
    }),
  ]);

  /** The steps of a line from one space to a port: where it enters each space, and where it leaves it. */
  const walk = (route: Route, start: { x: number; space: number }, end: Port) => {
    const steps: { space: number; enter: number; leave: number }[] = [];
    const way = Math.sign(end.space - start.space);
    let enter = start.x;
    for (let space = start.space; space !== end.space; space += way) {
      const row = way > 0 ? space + 1 : space;
      const leave =
        route.passages.get(row) ??
        take({
          owner: route.owner,
          x: end.x,
          range: { from: -Infinity, to: Infinity },
          spaces: [row - 1, row],
          row,
        });
      route.passages.set(row, leave);
      addToCrossbar(route, space, enter, space === start.space || way > 0);
      addToCrossbar(route, space, leave, way < 0);
      steps.push({ space, enter, leave });
      enter = leave;
    }
    addToCrossbar(route, end.space, enter, way >= 0);
    addToCrossbar(route, end.space, end.x, end.side === "bottom");
    steps.push({ space: end.space, enter, leave: end.x });
    return steps;
  };
  type Steps = ReturnType<typeof walk>;
  const finish = (route: Route, start: Point, steps: Steps, end: Port) => {
    const points = [start];
    for (const { space, enter, leave } of steps) {
      const y = route.heights.get(space) ?? 0;
      points.push({ x: enter, y }, { x: leave, y });
    }
    return withoutExtra([...points, end]).map(({ x, y }) => ({ x: mirror(x), y }));
  };

  const coupleWays = [...couples.values()].map((couple) => {
    const { areNeighbours, cards: [a, b], route } = couple;
    if (areNeighbours) {
      const y = (a.top + a.bottom) / 2;
      const path = [a.right, b.left].map((x) => ({ x: mirror(x), y }));
      return { couple, x: middleOf(couple), y: () => y, path: () => path };
    }
    const start = ports(a, "bottom", route);
    const end = ports(b, a.row < b.row ? "top" : "bottom", route);
    const steps = walk(route, start, end);
    const last = steps.at(-1) ?? { enter: start.x, leave: end.x };
    const range = { from: Math.min(last.enter, last.leave), to: Math.max(last.enter, last.leave) };
    const x = (range.from + range.to) / 2;
    return {
      couple,
      x: take({ owner: route.owner, x, range, spaces: [end.space] }),
      y: () => route.heights.get(end.space) ?? 0,
      path: () => finish(route, start, steps, end),
    };
  });
  const wayOf = new Map(coupleWays.map((way) => [way.couple, way]));

  const childWays = groups.flatMap(({ parents, children, couple, route }) => {
    const way = couple && wayOf.get(couple);
    const starts =
      couple && way
        ? [{ x: way.x, space: startSpace(couple), y: way.y }]
        : find(cards, parents).map((card) => {
            const { x, y, space } = ports(card, "bottom", route);
            return { x, space, y: () => y };
          });
    const space = Math.min(...starts.map((start) => start.space));
    return find(cards, children).map((card) => {
      const end = ports(card, sideTo(card, space), route);
      const all = starts.map((start) => ({ start, steps: walk(route, start, end) }));
      return {
        couple: couple?.number,
        parents,
        child: card.id,
        paths: () => all.map(({ start, steps }) => finish(route, { x: start.x, y: start.y() }, steps, end)),
      };
    });
  });

  setHeights([...couples.values(), ...groups].map(({ route }) => route), sizes);
  return {
    couples: coupleWays.map(({ couple, path }) => ({
      couple: couple.number,
      partners: couple.partners,
      path: path(),
    })),
    children: childWays.map((line) => ({ ...line, paths: line.paths() })),
  };
}

function readCards({ cards }: Places, sizes: Sizes, mirror: (x: number) => number) {
  return new Map(
    [...cards].map(([id, { x, y }]): [string, Card] => {
      const left = Math.min(mirror(x), mirror(x + sizes.cardWidth));
      const row = Math.round(y / sizes.rowDistance);
      return [id, { id, row, left, right: left + sizes.cardWidth, top: y, bottom: y + sizes.cardHeight }];
    }),
  );
}

function find(cards: Map<string, Card>, ids: Links["people"]) {
  return ids.flatMap((id) => cards.get(id) ?? []);
}

function makeRoute(owner: string, isCouple: boolean): Route {
  return { owner, isCouple, passages: new Map(), crossbars: new Map(), heights: new Map() };
}

/** All couples by the IDs of the two partners. The numbers follow the IDs of the unions, so a new couple comes last. */
function findCouples({ unions }: Family, cards: Map<string, Card>) {
  const couples = new Map<string, Couple>();
  for (const { partnerIds } of unions.toSorted((a, b) => (a.id < b.id ? -1 : 1))) {
    const [one = "", two = ""] = partnerIds.toSorted();
    const [a, b] = find(cards, [one, two]).sort((a, b) => a.row - b.row || a.left - b.left);
    if (!a || !b) continue;
    const isBetween = ({ row, left }: Card) => row === a.row && left > a.left && left < b.left;
    couples.set(`${one} ${two}`, {
      number: couples.size,
      partners: [one, two],
      cards: [a, b],
      areNeighbours: a.row === b.row && ![...cards.values()].some(isBetween),
      route: makeRoute(`${one} ${two}`, true),
    });
  }
  return couples;
}

/** Lines can't go through cards, and do not go between two partners who stand next to each other. */
function findWalls(cards: Map<string, Card>, couples: Iterable<Couple>) {
  const walls: { from: number; to: number }[][] = [];
  const add = (row: number, from: number, to: number) => (walls[row] ??= []).push({ from, to });
  for (const { row, left, right } of cards.values()) add(row, left, right);
  for (const { areNeighbours, cards: [a, b] } of couples) if (areNeighbours) add(a.row, a.right, b.left);
  return walls;
}

/** The space where the line to the children of a couple starts. */
function startSpace({ cards: [a, b] }: Couple) {
  return a.row < b.row ? b.row - 1 : a.row;
}

/** A line reaches a card from above, if it does not start as low as the card or lower. */
function sideTo({ row }: Card, space: number): Port["side"] {
  return row > space ? "top" : "bottom";
}

/** A line that needs a port. */
interface Need {
  card: Card;
  side: Port["side"];
  route: Route;
  /** The middle of the cards at the other end. */
  toward: number;
}

function leaving(card: Card, route: Route, others: Card[]): Need {
  return { card, side: "bottom", route, toward: middle(others) };
}

function reaching(card: Card, space: number, route: Route, others: Card[]): Need {
  return { card, side: sideTo(card, space), route, toward: middle(others) };
}

function middle(cards: Card[]) {
  return cards.reduce((sum, { left, right }) => sum + (left + right) / 2, 0) / cards.length;
}

/** Spreads the ports over the side of each card, in the order of the cards at the other end. */
function makePorts(take: ReturnType<typeof makeTaker>, needs: Need[]) {
  const key = ({ id }: Card, side: Port["side"]) => `${side} ${id}`;
  const needsOf = new Map<string, Need[]>();
  for (const need of needs) {
    const name = key(need.card, need.side);
    needsOf.set(name, [...(needsOf.get(name) ?? []), need]);
  }

  const ports = new Map<string, Map<Route, Port>>();
  // A single port stays in the middle of its card, if it can. So the cards with one port come first.
  for (const [name, all] of [...needsOf].sort(([, a], [, b]) => a.length - b.length)) {
    all.sort((a, b) => a.toward - b.toward);
    const found = new Map<Route, Port>();
    all.forEach(({ card, side, route }, index) => {
      const space = side === "top" ? card.row - 1 : card.row;
      const x = take({
        owner: route.owner,
        x: card.left + ((card.right - card.left) * (index + 1)) / (all.length + 1),
        range: { from: card.left + lineDistance, to: card.right - lineDistance },
        spaces: [space],
      });
      found.set(route, { x, y: side === "top" ? card.top : card.bottom, space, side });
    });
    ports.set(name, found);
  }

  return (card: Card, side: Port["side"], route: Route): Port => {
    const port = ports.get(key(card, side))?.get(route);
    if (!port) throw new Error(`no port on the ${side} of ${card.id}`);
    return port;
  };
}

function addToCrossbar({ crossbars }: Route, space: number, x: number, isAbove: boolean) {
  const crossbar = crossbars.get(space) ?? { above: new Set(), below: new Set() };
  (isAbove ? crossbar.above : crossbar.below).add(x);
  crossbars.set(space, crossbar);
}

/** Divides the height of each space between the crossbars in it. */
function setHeights(routes: Route[], sizes: Sizes) {
  for (const space of new Set(routes.flatMap(({ crossbars }) => [...crossbars.keys()]))) {
    // The line to the children goes down from the line of the couple. So all couples are above all children.
    let count = 0;
    const levels: [Route, number][] = [];
    for (const isCouple of [true, false]) {
      const here = routes.flatMap((route) => {
        const crossbar = route.isCouple === isCouple && route.crossbars.get(space);
        return crossbar ? [{ route, crossbar }] : [];
      });
      const first = count;
      findLevels(here.map(({ crossbar }) => crossbar)).forEach((level, index) => {
        const route = here[index]?.route;
        if (route) levels.push([route, first + level]);
        count = Math.max(count, first + level + 1);
      });
    }
    const top = space * sizes.rowDistance + sizes.cardHeight;
    const height = sizes.rowDistance - sizes.cardHeight;
    for (const [route, level] of levels) route.heights.set(space, top + (height * (level + 1)) / (count + 1));
  }
}

/** Leaves out the points where the line does not turn. */
function withoutExtra(points: Point[]) {
  const needed: Point[] = [];
  for (const point of points) {
    const last = needed.at(-1);
    const before = needed.at(-2);
    if (last?.x === point.x && last.y === point.y) continue;
    const goesOn =
      last && before && ((before.x === last.x && last.x === point.x) || (before.y === last.y && last.y === point.y));
    if (goesOn) needed.pop();
    needed.push(point);
  }
  return needed;
}
