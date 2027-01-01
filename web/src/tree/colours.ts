/** The theme has this many colours for couples. With more couples, the colours repeat. */
export const coupleColours = 6;

/** Gives the colour of a couple by its number, from 0. Parents who are no couple have a neutral one. */
export function coupleColour(couple: number | undefined) {
  return couple === undefined ? "var(--color-muted)" : `var(--color-couple-${String((couple % coupleColours) + 1)})`;
}
