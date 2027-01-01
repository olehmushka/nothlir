import { useEffectEvent, useLayoutEffect, useRef, useState } from "react";

import { type Box, type Content, isInside, type View, visiblePart, type WindowSize } from "./tree/window";
import { makeMovement, type TreeMovement } from "./treeMovement";

/** In a smaller tree, there is no space for the labels between the cards. */
const smallestWithLabels = 0.3;

interface Layout {
  content: Content;
  middle: Box;
  /** The places of all cards, by the IDs of the people. */
  boxes: Map<string, Box>;
}

/**
 * Connects the movement of the tree with the page. Each movement changes only styles. React draws again only when
 * other cards come near to the window, and "near" is the part of the tree that it must draw.
 *
 * When the tree changes, one card stays in its place of the window: the first one of "staying" that was there before. The
 * tree can also start with a card in a given place.
 */
export function useTreeMovement(
  { content, middle, boxes }: Layout,
  staying: string[],
  start?: { personId: string; place: View },
) {
  const windowRef = useRef<HTMLDivElement>(null);
  const treeRef = useRef<HTMLDivElement>(null);
  const labelsRef = useRef<HTMLDivElement>(null);
  const movement = useRef<TreeMovement>(null);
  const [near, setNear] = useState<Box>();

  const findStart = useEffectEvent((): View | undefined => {
    const box = start && boxes.get(start.personId);
    if (!box) return undefined;
    const { k, x, y } = start.place;
    return { k, x: x - box.x * k, y: y - box.y * k };
  });
  useLayoutEffect(() => {
    if (!windowRef.current) return;
    const moveStyles = ({ k, x, y }: View) => {
      if (!treeRef.current || !labelsRef.current) return;
      treeRef.current.style.transform = `translate(${String(x)}px, ${String(y)}px) scale(${String(k)})`;
      const labels = labelsRef.current;
      labels.style.setProperty("--view-y", `${String(y)}px`);
      labels.style.setProperty("--view-k", String(k));
      labels.hidden = k < smallestWithLabels;
    };
    let drawn: Box | undefined;
    const made = makeMovement(windowRef.current, (view, size) => {
      moveStyles(view);
      if (drawn && isEnough(drawn, view, size)) return;
      drawn = visiblePart(view, size, 0.5);
      setNear(drawn);
    }, findStart());
    movement.current = made;
    return () => {
      made.stop();
      movement.current = null;
    };
  }, []);

  const lastBoxes = useRef<Map<string, Box>>(undefined);
  const setTree = useEffectEvent(() => {
    const last = lastBoxes.current;
    lastBoxes.current = boxes;
    const [stays] = staying.flatMap((id) => {
      const [from, to] = [last?.get(id), boxes.get(id)];
      return from && to ? [{ from, to }] : [];
    });
    movement.current?.setTree(content, middle, stays);
  });
  useLayoutEffect(() => {
    setTree();
  }, [content, middle, boxes]);

  return { windowRef, treeRef, labelsRef, near, movement };
}

/** The drawn part must go over the edges of the window. But when the tree gets larger, it must not stay much too large. */
function isEnough(drawn: Box, view: View, size: WindowSize) {
  return isInside(visiblePart(view, size, 0.25), drawn) && drawn.width <= 2 * visiblePart(view, size, 0.5).width;
}
