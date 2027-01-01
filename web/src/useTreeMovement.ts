import { useLayoutEffect, useRef, useState } from "react";

import { type Box, type Content, isInside, type View, visiblePart, type WindowSize } from "./tree/window";
import { makeMovement, type TreeMovement } from "./treeMovement";

/** In a smaller tree, there is no space for the labels between the cards. */
const smallestWithLabels = 0.3;

/**
 * Connects the movement of the tree with the page. Each movement changes only styles. React draws again only when
 * other cards come near to the window, and "near" is the part of the tree that it must draw.
 */
export function useTreeMovement(content: Content, middle: Box) {
  const windowRef = useRef<HTMLDivElement>(null);
  const treeRef = useRef<HTMLDivElement>(null);
  const labelsRef = useRef<HTMLDivElement>(null);
  const movement = useRef<TreeMovement>(null);
  const [near, setNear] = useState<Box>();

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
    });
    movement.current = made;
    return () => {
      made.stop();
      movement.current = null;
    };
  }, []);

  useLayoutEffect(() => {
    movement.current?.setTree(content, middle);
  }, [content, middle]);

  return { windowRef, treeRef, labelsRef, near, movement };
}

/** The drawn part must go over the edges of the window. But when the tree gets larger, it must not stay much too large. */
function isEnough(drawn: Box, view: View, size: WindowSize) {
  return isInside(visiblePart(view, size, 0.25), drawn) && drawn.width <= 2 * visiblePart(view, size, 0.5).width;
}
