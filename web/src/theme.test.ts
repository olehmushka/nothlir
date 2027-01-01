import { expect, test } from "vitest";

import css from "./theme.css?raw";
import { coupleColours } from "./tree/colours";

const colours = new Map(
  [...css.matchAll(/--color-([\w-]+): light-dark\((#[0-9a-f]{6}), (#[0-9a-f]{6})\);/g)].map(
    ([, name = "", light = "", dark = ""]) => [name, { light, dark }],
  ),
);

// Every text colour, with each background that it can be on. The browser tests measure the real pages, but no page has a
// dialog or a disabled button yet.
const pairs = ["text", "muted", "accent", "danger"]
  .flatMap((text) => ["page", "surface", "hover"].map((background) => [text, background] as const))
  .concat([
    ["on-accent", "accent"],
    ["on-male", "male"],
    ["on-female", "female"],
  ]);

// The lines of the tree go over the page. The last one is for parents who are no couple.
const lines = [...Array.from({ length: coupleColours }, (_, index) => `couple-${String(index + 1)}`), "muted"];

test("MAP-013: every colour has a light and a dark value", () => {
  expect(colours.size).toBeGreaterThan(0);
  expect(colours.size).toBe([...css.matchAll(/--color-[\w-]+:/g)].length);
});

test.each(pairs)("MAP-013: the text colour %s is easy to read on %s", (text, background) => {
  for (const mode of ["light", "dark"] as const) {
    expect(contrast(colour(text, mode), colour(background, mode)), mode).toBeGreaterThanOrEqual(4.5);
  }
});

// A line is not a text, so WCAG 2 asks for less: https://www.w3.org/TR/WCAG22/#non-text-contrast
test.each(lines)("MAP-013: a line with the colour %s is easy to see on the page", (line) => {
  for (const mode of ["light", "dark"] as const) {
    expect(contrast(colour(line, mode), colour("page", mode)), mode).toBeGreaterThanOrEqual(3);
  }
});

test("MAP-013: the theme has all colours of couples, and no two are the same", () => {
  const couples = [...colours].filter(([name]) => name.startsWith("couple-"));
  expect(couples).toHaveLength(coupleColours);
  for (const mode of ["light", "dark"] as const) {
    expect(new Set(couples.map(([, values]) => values[mode])).size, mode).toBe(coupleColours);
  }
});

function colour(name: string, mode: "light" | "dark") {
  const found = colours.get(name);
  if (found === undefined) {
    throw new Error(`theme.css has no colour ${name}`);
  }
  return found[mode];
}

/** The formula is from WCAG 2: https://www.w3.org/TR/WCAG22/#dfn-contrast-ratio */
function contrast(first: string, second: string) {
  const [dark = 0, light = 0] = [luminance(first), luminance(second)].sort((a, b) => a - b);
  return (light + 0.05) / (dark + 0.05);
}

function luminance(hex: string) {
  const [red = 0, green = 0, blue = 0] = [1, 3, 5].map((start) => {
    const part = parseInt(hex.slice(start, start + 2), 16) / 255;
    return part <= 0.04045 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}
