import {
  type CSSProperties,
  type FocusEvent,
  Fragment,
  type RefObject,
  useEffectEvent,
  useImperativeHandle,
  useLayoutEffect,
  useMemo,
  useState,
} from "react";
import { Button, type PressEvent } from "react-aria-components";
import { FormattedMessage, type IntlShape, useIntl } from "react-intl";

import type { components } from "./api.gen";
import { useLanguage } from "./LanguageContext";
import type { Language } from "./languages";
import { PersonCard } from "./PersonCard";
import type { RelativeLink } from "./RelativeForm";
import { coupleColour } from "./tree/colours";
import { findLines, type Lines, type Point } from "./tree/lines";
import { findPlaces, type Sizes } from "./tree/places";
import { type Box, touches, type View } from "./tree/window";
import { useTreeMovement } from "./useTreeMovement";
import "./tree.css";

type TreeView = components["schemas"]["TreeView"];
type ViewedPerson = TreeView["people"][number];

/** Someone who was just added from the tree (KIN-028). */
export interface Added {
  personId: string;
  /** The person from whom they were added. This card stays in its place. */
  fromId: string;
  /** Where that card was in the window. It is missing when the tree did not show it. */
  place: View | undefined;
}

/** Gives the place of a card in the window. */
export type PlaceOf = (personId: string) => View | undefined;

interface Props {
  view: TreeView;
  /** The person in the panel. They may be outside this view. */
  chosenId?: string;
  /** The chosen person, when they were just added. */
  added?: Added;
  /** Someone whose card must be in the page, because it can get the focus. */
  focusNextId?: string;
  placeOf?: RefObject<PlaceOf | null>;
  onChoose: (personId: string) => void;
  /** Opens the form for a relative of the chosen person. */
  onAdd: (link: RelativeLink) => void;
}

interface CardSizes extends Sizes {
  /** The width and the height of a button that adds a relative. It fits between two partners. */
  addButton: number;
  /** The space between this button and the card. */
  addSpace: number;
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

function MovingPicture({
  view,
  chosenId,
  added,
  focusNextId,
  placeOf,
  onChoose,
  onAdd,
  direction,
}: Props & Pick<Language, "direction">) {
  const intl = useIntl();
  const layout = useMemo(() => layOut(view, direction), [view, direction]);
  const { sizes, content, boxes, rows, lines } = layout;
  const { windowRef, treeRef, labelsRef, near, movement } = useTreeMovement(
    layout,
    [chosenId, added?.fromId, view.people[0]?.id].filter((id) => id !== undefined),
    added?.place && { personId: added.fromId, place: added.place },
  );
  const [focusedId, setFocusedId] = useState<string>();
  // When the panel closes, the focus returns to this card, so it stays in the page.
  const [lastChosenId, setLastChosenId] = useState(chosenId);
  if (chosenId !== undefined && chosenId !== lastChosenId) setLastChosenId(chosenId);

  const showChosen = useEffectEvent(() => {
    const box = chosenId === undefined ? undefined : boxes.get(chosenId);
    if (!box) return;
    const withButtons = aroundButtons(box, sizes);
    // KIN-028: after someone was added, the card from which they were added must not move.
    if (added) movement.current?.keepCard(withButtons);
    else movement.current?.showCard(withButtons);
  });
  // This comes before the window gets smaller for the panel, so the card stays visible then (MAP-010).
  useLayoutEffect(() => {
    showChosen();
  }, [chosenId]);

  useImperativeHandle(
    placeOf,
    () => (personId) => {
      const box = boxes.get(personId);
      return box && movement.current?.placeOf(box);
    },
    [boxes, movement],
  );

  // The keyboard goes to the next card in the page. So the cards before and after the one with the focus must be there.
  // It comes into the tree at the first or the last card, as if everyone were in the page.
  const order = rows.flatMap(({ people }) => people.map(({ person }) => person.id));
  const focusedAt = focusedId === undefined ? -1 : order.indexOf(focusedId);
  const reachable = new Set([
    ...order.slice(0, 1),
    ...order.slice(-1),
    lastChosenId,
    focusNextId,
    ...(focusedAt < 0 ? [] : order.slice(Math.max(0, focusedAt - 1), focusedAt + 2)),
  ]);
  const isNear = (box: Box) => near !== undefined && touches(box, near);

  /** Does nothing when the press of a pointer became a movement of the tree. */
  const press = ({ pointerType }: PressEvent, act: () => void) => {
    const isPointer = pointerType === "mouse" || pointerType === "touch" || pointerType === "pen";
    if (!isPointer || !movement.current?.hasMoved()) act();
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
                    <Fragment key={person.id}>
                      <PersonCard
                        person={person}
                        place={box}
                        sizes={sizes}
                        isChosen={person.id === chosenId}
                        onFocus={(event) => {
                          focusCard(person.id, box, event);
                        }}
                        onPress={(event) => {
                          press(event, () => {
                            // Someone who was just added can be partly outside the window. A press brings them in.
                            if (person.id === chosenId) movement.current?.showCard(aroundButtons(box, sizes));
                            onChoose(person.id);
                          });
                        }}
                      />
                      {person.id === chosenId &&
                        addButtons(box, sizes, direction).map(({ link, label, left, top }) => (
                          <Button
                            key={link}
                            className="add-button"
                            aria-label={intl.formatMessage({ id: label })}
                            style={{ left, top, width: sizes.addButton, height: sizes.addButton }}
                            onPress={(event) => {
                              press(event, () => {
                                onAdd(link);
                              });
                            }}
                          >
                            <Sign path="M2 8H14M8 2V14" />
                          </Button>
                        ))}
                    </Fragment>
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

/** KIN-028: the places of the three buttons. They are outside the card, so they cover no name. */
function addButtons({ x, y, width, height }: Box, { addButton, addSpace }: CardSizes, direction: Language["direction"]) {
  const middleX = x + (width - addButton) / 2;
  const middleY = y + (height - addButton) / 2;
  const side = direction === "rtl" ? x - addSpace - addButton : x + width + addSpace;
  return [
    { link: "parent", label: "relative.addParent", left: middleX, top: y - addSpace - addButton },
    { link: "partner", label: "relative.addPartner", left: side, top: middleY },
    { link: "child", label: "relative.addChild", left: middleX, top: y + height + addSpace },
  ] as const;
}

/** The card with the space for its buttons. */
function aroundButtons({ x, y, width, height }: Box, { addButton, addSpace }: CardSizes): Box {
  const space = addButton + addSpace;
  return { x: x - space, y: y - space, width: width + 2 * space, height: height + 2 * space };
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
  const boxes = new Map([...places.cards].map(([id, place]) => [id, boxOf(place)]));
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
    boxes,
    rows,
    lines: joinLines(findLines(view, places, sizes, direction)),
  };
}

/** The sizes are for letters of 16 pixels. They grow with the letters, when the user chose larger ones in the browser. */
function findSizes(): CardSizes {
  const scale = (parseFloat(getComputedStyle(document.documentElement).fontSize) || 16) / 16;
  return {
    cardWidth: 172 * scale,
    cardHeight: 78 * scale,
    rowDistance: 184 * scale,
    partnerGap: 28 * scale,
    gap: 40 * scale,
    addButton: 24 * scale,
    addSpace: 2 * scale,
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
