import { select } from "d3-selection";
// This gives every selection the function "transition".
import "d3-transition";
import { zoom, type ZoomTransform, zoomIdentity, zoomTransform } from "d3-zoom";

import {
  type Box,
  type Content,
  fitAll,
  keepNear,
  largest,
  showCard,
  smallest,
  startAt,
  type View,
  type WindowSize,
  zoomBy,
} from "./tree/window";

/** A press may move this far in pixels. A longer movement moves the tree. */
const pressDistance = 8;
const glideTime = 250;

export type TreeMovement = ReturnType<typeof makeMovement>;

/**
 * Moves and zooms the tree inside its window (D0011). The mouse, the wheel, fingers and the functions here all change
 * one transform. Each change goes to "onMove", and not through the state of React.
 */
export function makeMovement(
  element: HTMLElement,
  onMove: (view: View, size: WindowSize) => void,
  /** Where the tree starts. Without it, the person in the middle is in the middle of the window. */
  startView?: View,
) {
  let size: WindowSize = { width: 0, height: 0 };
  /** The left side of the window in the page. */
  let left = 0;
  let tree: { content: Content; middle: Box } | undefined;
  let hasStarted = false;
  /** The place where the tree glides to. */
  let goal: View | undefined;
  /** The card that must stay visible when the window changes. */
  let shownCard: Box | undefined;
  let hasMoved = false;
  let pressStart = { x: 0, y: 0 };

  const selection = select<HTMLElement, unknown>(element);
  const behaviour = zoom<HTMLElement, unknown>()
    .clickDistance(pressDistance)
    .extent(() => [
      [0, 0],
      [size.width, size.height],
    ])
    .constrain((view) => (tree ? toTransform(keepNear(view, tree.content, size)) : view))
    // The tree goes straight to its new place. The normal way of d3 makes everything small on the way.
    .interpolate((from, to) => (t) => [mix(from[0], to[0], t), mix(from[1], to[1], t), mix(from[2], to[2], t)])
    .on("start", ({ sourceEvent }: { sourceEvent: unknown }) => {
      element.toggleAttribute("data-moving", true);
      if (!sourceEvent) return;
      goal = undefined;
      shownCard = undefined;
    })
    .on("zoom", ({ transform }: { transform: ZoomTransform }) => {
      onMove(transform, size);
    })
    .on("end", () => {
      element.toggleAttribute("data-moving", false);
      goal = undefined;
    });
  // Two quick presses on a card must not zoom.
  selection.call(behaviour).on("dblclick.zoom", null);

  /** Changes the view from where the tree is now, or from where it glides to. */
  const go = (change: (from: View, content: Content) => View, isGliding: boolean) => {
    if (!tree || !hasStarted) return;
    const from = goal ?? zoomTransform(element);
    const to = change(from, tree.content);
    if (to.k === from.k && to.x === from.x && to.y === from.y) return;
    selection.interrupt();
    if (isGliding && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
      goal = to;
      selection
        .transition()
        .duration(glideTime)
        .call((glide) => {
          behaviour.transform(glide, toTransform(to));
        });
    } else {
      goal = undefined;
      behaviour.transform(selection, toTransform(to));
    }
  };

  const setLimits = () => {
    if (tree) behaviour.scaleExtent([smallest(tree.content, size), largest]);
  };
  const start = () => {
    if (hasStarted || !tree || size.width === 0 || size.height === 0) return;
    hasStarted = true;
    behaviour.transform(selection, toTransform(startView ?? startAt(tree.content, tree.middle, size)));
  };

  const readSize = () => {
    const old = size;
    const oldLeft = left;
    left = element.getBoundingClientRect().left;
    size = { width: element.clientWidth, height: element.clientHeight };
    setLimits();
    if (!hasStarted) {
      start();
      return;
    }
    if (size.width === old.width && size.height === old.height) return;
    const card = shownCard;
    // The middle of the window stays over the same place of the tree. But when the panel opens next to a card, the card
    // stays in its place on the screen. In Hebrew, the panel opens at the left side.
    const moveX = card ? oldLeft - left : (size.width - old.width) / 2;
    const moveY = card ? 0 : (size.height - old.height) / 2;
    // A larger window shows more of the tree, also when nothing moves.
    onMove(zoomTransform(element), size);
    go(({ k, x, y }, content) => {
      const moved = keepNear({ k, x: x + moveX, y: y + moveY }, content, size);
      return card ? showCard(moved, card, size) : moved;
    }, false);
  };
  const observer = new ResizeObserver(readSize);
  observer.observe(element);
  readSize();

  // The library of the cards calls it a press when the pointer ends on the same card, also after a long way with it.
  const startPress = (event: PointerEvent) => {
    // A second finger zooms, so this is not a press.
    hasMoved = !event.isPrimary;
    if (event.isPrimary) pressStart = { x: event.clientX, y: event.clientY };
  };
  const movePress = (event: PointerEvent) => {
    if (Math.hypot(event.clientX - pressStart.x, event.clientY - pressStart.y) > pressDistance) hasMoved = true;
  };
  // At its largest or smallest size, d3 leaves the wheel to the browser, which would zoom the page.
  const stopWheel = (event: WheelEvent) => {
    event.preventDefault();
  };
  element.addEventListener("pointerdown", startPress, true);
  element.addEventListener("pointermove", movePress, true);
  element.addEventListener("wheel", stopWheel, { capture: true, passive: false });

  return {
    /** Gives the tree, or a changed one. Then a card that was "from" one place to another stays where it is in the window. */
    setTree(content: Content, middle: Box, { from, to }: { from: Box; to: Box } = { from: middle, to: middle }) {
      tree = { content, middle };
      setLimits();
      if (!hasStarted) {
        start();
        return;
      }
      const [moveX, moveY] = [from.x - to.x, from.y - to.y];
      if (shownCard) shownCard = { ...shownCard, x: shownCard.x - moveX, y: shownCard.y - moveY };
      go(({ k, x, y }) => ({ k, x: x + moveX * k, y: y + moveY * k }), false);
    },
    /** Where the left top corner of a card is in the window, and how large the tree is. */
    placeOf(card: Box): View {
      const { k, x, y } = zoomTransform(element);
      return { k, x: x + card.x * k, y: y + card.y * k };
    },
    zoomBy(factor: number) {
      shownCard = undefined;
      go((from, content) => zoomBy(from, factor, content, size), true);
    },
    showEveryone() {
      shownCard = undefined;
      go((_, content) => fitAll(content, size), true);
    },
    showCard(card: Box) {
      shownCard = card;
      go((from) => showCard(from, card, size), true);
    },
    /** Nothing moves now. But when the window changes later, this card must be visible. */
    keepCard(card: Box) {
      shownCard = card;
    },
    /** Tells if the last press of a mouse or a finger became a movement. */
    hasMoved: () => hasMoved,
    stop() {
      observer.disconnect();
      selection.interrupt().on(".zoom", null);
      element.removeEventListener("pointerdown", startPress, true);
      element.removeEventListener("pointermove", movePress, true);
      element.removeEventListener("wheel", stopWheel, true);
    },
  };
}

function toTransform({ k, x, y }: View) {
  return zoomIdentity.translate(x, y).scale(k);
}

function mix(from: number, to: number, t: number) {
  return from + (to - from) * t;
}
