import { type CSSProperties, useMemo } from "react";
import { type IntlShape, useIntl } from "react-intl";

import type { components } from "./api.gen";
import { useLanguage } from "./LanguageContext";
import type { Language } from "./languages";
import { PersonCard } from "./PersonCard";
import { coupleColour } from "./tree/colours";
import { findLines, type Lines, type Point } from "./tree/lines";
import { findPlaces, type Sizes } from "./tree/places";
import "./tree.css";

type TreeView = components["schemas"]["TreeView"];
type ViewedPerson = TreeView["people"][number];

interface Props {
  treeId: string;
  view: TreeView;
}

/** Draws everyone around the person in the middle as cards, with one SVG picture of the lines behind them (D0011). */
export function TreePicture({ treeId, view }: Props) {
  const intl = useIntl();
  const { direction } = useLanguage().language;
  const { sizes, places, rows, lines } = useMemo(() => layOut(view, direction), [view, direction]);

  return (
    <div
      className="tree-picture"
      style={
        {
          "--tree-width": `${String(places.width)}px`,
          "--row-distance": `${String(sizes.rowDistance)}px`,
          "--card-height": `${String(sizes.cardHeight)}px`,
        } as CSSProperties
      }
    >
      <svg className="tree-lines" width={places.width} height={places.height} aria-hidden>
        {lines.map(({ key, colour, path }) => (
          <g key={key}>
            <path className="tree-line-edge" d={path} />
            <path className="tree-line" d={path} style={{ stroke: colour }} />
          </g>
        ))}
      </svg>
      {rows.map(({ generation, people }) => {
        const label = rowLabel(intl, generation, people.length);
        return (
          <div key={generation} className="tree-row" role="group" aria-label={label}>
            {/* The group says the same text to a screen reader. */}
            <span className="tree-row-label" aria-hidden>
              {label}
            </span>
            <div className="tree-row-cards">
              {people.map(({ person, place }) => (
                <PersonCard key={person.id} treeId={treeId} person={person} place={place} sizes={sizes} />
              ))}
            </div>
          </div>
        );
      })}
    </div>
  );
}

function layOut(view: TreeView, direction: Language["direction"]) {
  const sizes = findSizes();
  const places = findPlaces(view, sizes, direction);

  const byGeneration = new Map<number, { person: ViewedPerson; place: Point }[]>();
  for (const person of view.people) {
    const place = places.cards.get(person.id);
    if (place === undefined) continue;
    byGeneration.set(person.generation, [...(byGeneration.get(person.generation) ?? []), { person, place }]);
  }
  // The keyboard follows the order of the cards in the page: row by row, and each row as people read.
  const forward = direction === "rtl" ? -1 : 1;
  const rows = [...byGeneration]
    .sort(([a], [b]) => a - b)
    .map(([generation, people]) => ({
      generation,
      people: people.sort((a, b) => (a.place.x - b.place.x) * forward),
    }));
  return { sizes, places, rows, lines: joinLines(findLines(view, places, sizes, direction)) };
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
  const families = new Map<string, { colour: string; path: string }>();
  const add = (key: string, couple: number | undefined, points: Point[]) => {
    const family = families.get(key) ?? { colour: coupleColour(couple), path: "" };
    family.path += `M${points.map(({ x, y }) => `${String(x)} ${String(y)}`).join("L")}`;
    families.set(key, family);
  };
  for (const { couple, path } of couples) add(String(couple), couple, path);
  for (const { couple, parents, paths } of children) {
    for (const path of paths) add(couple === undefined ? parents.join(" ") : String(couple), couple, path);
  }
  return [...families].map(([key, family]) => ({ key, ...family }));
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
