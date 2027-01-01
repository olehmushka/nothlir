import { family } from "./family";

const generations = 6;
const couplesInRow = 25;

/** 300 people in six generations. Every person in a lower row has parents, and every couple there is related in some way. */
export const relativesMarry = makeFamily();

function makeFamily() {
  const rows: Record<number, string[]> = {};
  const couples: [string, string][] = [];
  const children = new Map<number, { of: string[]; are: string[] }>();
  for (let row = 0; row < generations; row++) {
    rows[row] = [];
    for (let couple = 0; couple < couplesInRow; couple++) {
      const number = row * couplesInRow + couple;
      const partners: [string, string] = [`wife ${String(number)}`, `husband ${String(number)}`];
      rows[row]?.push(...partners);
      couples.push(partners);
      children.set(number, { of: partners, are: [] });
      if (row === 0) continue;
      const above = (row - 1) * couplesInRow;
      // The steps have no common divisor with the number of couples, so the families are mixed in every row.
      children.get(above + ((couple * 2) % couplesInRow))?.are.push(partners[0]);
      children.get(above + ((couple * 3 + row) % couplesInRow))?.are.push(partners[1]);
    }
  }
  return family(rows, couples, [...children.values()]);
}
