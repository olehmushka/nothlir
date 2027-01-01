import { type CSSProperties, type FocusEvent, useEffectEvent, useLayoutEffect, useMemo, useState } from "react";
import { Button, type PressEvent } from "react-aria-components";
import { FormattedMessage, type IntlShape, useIntl } from "react-intl";

import type { components } from "./api.gen";
import { useLanguage } from "./LanguageContext";
import type { Language } from "./languages";
import { PersonCard } from "./PersonCard";
import { coupleColour } from "./tree/colours";
import { findLines, type Lines, type Point } from "./tree/lines";
import { findPlaces, type Sizes } from "./tree/places";
import { type Box, touches } from "./tree/window";
import { useTreeMovement } from "./useTreeMovement";
import "./tree.css";

type TreeView = components["schemas"]["TreeView"];
type ViewedPerson = TreeView["people"][number];

interface Props {
  view: TreeView;
  /** The person in the panel. They may be outside this view. */
  chosenId?: string;
  onChoose: (personId: string) => void;
}

/** One press on "larger" or "smaller" changes the size this many times. */
const zoomStep = 1.4;

/** Draws everyone around the person in the middle as cards, with one SVG picture of the lines behind them (D0011). */
export function TreePicture(props: Props) {
  const { direction } = useLanguage().language;
  // With another person in the middle or a mirrored picture, the old place in the window means nothing.
  const key = `${direction} ${props.view.people[0]?.id ?? ""}`;
  return <MovingPicture key={key} {...props} direction={direction} />;
}

function MovingPicture({ view, chosenId, onChoose, direction }: Props & Pick<Language, "direction">) {
  const intl = useIntl();
  const { sizes, content, middle, rows, lines } = useMemo(() => layOut(view, direction), [view, direction]);
  const { windowRef, treeRef, labelsRef, near, movement } = useTreeMovement(content, middle);
  const [focusedId, setFocusedId] = useState<string>();
  // When the panel closes, the focus returns to this card, so it stays in the page.
  const [lastChosenId, setLastChosenId] = useState(chosenId);
  if (chosenId !== undefined && chosenId !== lastChosenId) setLastChosenId(chosenId);

  const showChosen = useEffectEvent(() => {
    const chosen = rows.flatMap(({ people }) => people).find(({ person }) => person.id === chosenId);
    if (chosen) movement.current?.showCard(chosen.box);
  });
  // This comes before the window gets smaller for the panel, so the card stays visible then (MAP-010).
  useLayoutEffect(() => {
    showChosen();
  }, [chosenId]);

  // The keyboard goes to the next card in the page. So the cards before and after the one with the focus must be there.
  // It comes into the tree at the first or the last card, as if everyone were in the page.
  const order = rows.flatMap(({ people }) => people.map(({ person }) => person.id));
  const focusedAt = focusedId === undefined ? -1 : order.indexOf(focusedId);
  const reachable = new Set([
    ...order.slice(0, 1),
    ...order.slice(-1),
    lastChosenId,
    ...(focusedAt < 0 ? [] : order.slice(Math.max(0, focusedAt - 1), focusedAt + 2)),
  ]);
  const isNear = (box: Box) => near !== undefined && touches(box, near);

  const pressCard = (id: string, { pointerType }: PressEvent) => {
    const isPointer = pointerType === "mouse" || pointerType === "touch" || pointerType === "pen";
    if (isPointer && movement.current?.hasMoved()) return;
    onChoose(id);
  };
  const focusCard = (id: string, box: Box, { target }: FocusEvent) => {
    setFocusedId(id);
    // A press also gives the focus, and then the card must not move away from the pointer.
    if (target.matches(":focus-visible")) movement.current?.showCard(box);
  };
  // When another window gets the focus, there is no new target. Then the card must stay, because the focus comes back.
  const leaveCards = ({ currentTarget, relatedTarget }: FocusEvent) => {
    if (relatedTarget && !currentTarget.contains(relatedTarget)) setFocusedId(undefined);
  };

  return (
    <div className="tree-picture">
      {/* The buttons come before the cards, so the keyboard reaches them first, also in a large tree. */}
      <div className="tree-buttons" role="group" aria-label={intl.formatMessage({ id: "view.size" })}>
        <Button
          aria-label={intl.formatMessage({ id: "view.larger" })}
          onPress={() => movement.current?.zoomBy(zoomStep)}
        >
          <Sign path="M2 8H14M8 2V14" />
        </Button>
        <Button
          aria-label={intl.formatMessage({ id: "view.smaller" })}
          onPress={() => movement.current?.zoomBy(1 / zoomStep)}
        >
          <Sign path="M2 8H14" />
        </Button>
        <Button onPress={() => movement.current?.showEveryone()}>
          <FormattedMessage id="view.everyone" />
        </Button>
      </div>
      <div className="tree-window" ref={windowRef}>
        <div className="tree-moving" ref={treeRef} onBlur={leaveCards}>
          <svg
            className="tree-lines"
            // The places are numbers from the left side, also in Hebrew.
            style={{ left: 0, top: 0 }}
            width={content.width}
            height={content.height}
            aria-hidden
          >
            {lines
              .filter(({ box }) => isNear(box))
              .map(({ key, colour, path }) => (
                <g key={key}>
                  <path className="tree-line-edge" d={path} />
                  <path className="tree-line" d={path} style={{ stroke: colour }} />
                </g>
              ))}
          </svg>
          {rows.map(({ generation, people }) => {
            const shown = people.filter(({ person, box }) => reachable.has(person.id) || isNear(box));
            return (
              shown.length > 0 && (
                <div key={generation} role="group" aria-label={rowLabel(intl, generation, people.length)}>
                  {shown.map(({ person, box }) => (
                    <PersonCard
                      key={person.id}
                      person={person}
                      place={box}
                      sizes={sizes}
                      isChosen={person.id === chosenId}
                      onFocus={(event) => {
                        focusCard(person.id, box, event);
                      }}
                      onPress={(event) => {
                        pressCard(person.id, event);
                      }}
                    />
                  ))}
                </div>
              )
            );
          })}
        </div>
        {/* The labels stay at the edge of the window and keep their size. The groups say the same to a screen reader. */}
        <div className="tree-labels" ref={labelsRef} aria-hidden>
          {rows.map(({ generation, people, top }) => (
            <span
              key={generation}
              className="tree-row-label"
              style={{ "--row-top": `${String(top - content.labelHeight)}px` } as CSSProperties}
            >
              {rowLabel(intl, generation, people.length)}
            </span>
          ))}
        </div>
      </div>
    </div>
  );
}

function Sign({ path }: { path: string }) {
  return (
    <svg className="tree-button-sign" viewBox="0 0 16 16" aria-hidden>
      <path d={path} />
    </svg>
  );
}

function layOut(view: TreeView, direction: Language["direction"]) {
  const sizes = findSizes();
  const places = findPlaces(view, sizes, direction);
  const boxOf = ({ x, y }: Point): Box => ({ x, y, width: sizes.cardWidth, height: sizes.cardHeight });

  const byGeneration = new Map<number, { person: ViewedPerson; box: Box }[]>();
  for (const person of view.people) {
    const place = places.cards.get(person.id);
    if (place === undefined) continue;
    const row = byGeneration.get(person.generation) ?? [];
    row.push({ person, box: boxOf(place) });
    byGeneration.set(person.generation, row);
  }
  // The keyboard follows the order of the cards in the page: row by row, and each row as people read.
  const forward = direction === "rtl" ? -1 : 1;
  const rows = [...byGeneration]
    .sort(([a], [b]) => a - b)
    .map(([generation, people]) => ({
      generation,
      people: people.sort((a, b) => (a.box.x - b.box.x) * forward),
      top: people[0]?.box.y ?? 0,
    }));
  return {
    sizes,
    // Between the card above and the label there is a small space for the lines.
    content: {
      width: places.width,
      height: places.height,
      labelHeight: (sizes.rowDistance - sizes.cardHeight) * 0.75,
    },
    // The server puts the person in the middle first.
    middle: boxOf(places.cards.get(view.people[0]?.id ?? "") ?? { x: 0, y: 0 }),
    rows,
    lines: joinLines(findLines(view, places, sizes, direction)),
  };
}

/** The sizes are for letters of 16 pixels. They grow with the letters, when the user chose larger ones in the browser. */
function findSizes(): Sizes {
  const scale = (parseFloat(getComputedStyle(document.documentElement).fontSize) || 16) / 16;
  return {
    cardWidth: 172 * scale,
    cardHeight: 78 * scale,
    rowDistance: 184 * scale,
    partnerGap: 28 * scale,
    gap: 40 * scale,
  };
}

/** Makes one path of all lines of a family, because its lines may touch. Lines of other families only cross it. */
function joinLines({ couples, children }: Lines) {
  const families = new Map<string, { colour: string; path: string; points: Point[] }>();
  const add = (key: string, couple: number | undefined, points: Point[]) => {
    const family = families.get(key) ?? { colour: coupleColour(couple), path: "", points: [] };
    family.path += `M${points.map(({ x, y }) => `${String(x)} ${String(y)}`).join("L")}`;
    family.points.push(...points);
    families.set(key, family);
  };
  for (const { couple, path } of couples) add(String(couple), couple, path);
  for (const { couple, parents, paths } of children) {
    for (const path of paths) add(couple === undefined ? parents.join(" ") : String(couple), couple, path);
  }
  return [...families].map(([key, { colour, path, points }]) => ({ key, colour, path, box: boxAround(points) }));
}

function boxAround(points: Point[]): Box {
  const xs = points.map(({ x }) => x);
  const ys = points.map(({ y }) => y);
  const x = Math.min(...xs);
  const y = Math.min(...ys);
  return { x, y, width: Math.max(...xs) - x, height: Math.max(...ys) - y };
}

/** Names the generation of a row. Only near rows have a word that is the same in every family. */
function rowLabel(intl: IntlShape, generation: number, count: number): string {
  switch (generation) {
    case -2:
      return intl.formatMessage({ id: "view.grandparents" });
    case -1:
      return intl.formatMessage({ id: "view.parents" });
    case 0:
      // The person in the middle is always in this row.
      return intl.formatMessage({ id: count === 1 ? "view.thisPerson" : "view.sameGeneration" });
    case 1:
      return intl.formatMessage({ id: "view.children" });
    case 2:
      return intl.formatMessage({ id: "view.grandchildren" });
    default:
      return intl.formatMessage(
        { id: generation < 0 ? "view.earlier" : "view.later" },
        { number: Math.abs(generation) },
      );
  }
}
