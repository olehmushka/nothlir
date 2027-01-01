import type { Family } from "../links";
import { family } from "./family";

/** Makes up a tree with this many people or a few more. Each row has 25 couples, and each couple has one child in the next row. */
export function manyPeople(count: number): Family {
  const perRow = 25;
  const rows: Record<number, string[]> = {};
  const couples: [string, string][] = [];
  const children: { of: string[]; are: string[] }[] = [];
  const name = (row: number, column: number, side: string) =>
    `${String(row).padStart(3, "0")}-${String(column).padStart(2, "0")}${side}`;
  for (let row = 0; row * perRow * 2 < count; row++) {
    const people: string[] = [];
    for (let column = 0; column < perRow; column++) {
      const couple: [string, string] = [name(row, column, "a"), name(row, column, "b")];
      people.push(...couple);
      couples.push(couple);
      if (row > 0) children.push({ of: [name(row - 1, column, "a"), name(row - 1, column, "b")], are: [couple[0]] });
    }
    rows[row] = people;
  }
  return family(rows, couples, children);
}
