import type { components } from "../api.gen";

type TreeView = components["schemas"]["TreeView"];

/** The part of a tree view that decides the places. Names and sexes do not. */
export type Family = Pick<TreeView, "parentages" | "unions"> & {
  people: Pick<TreeView["people"][number], "id" | "generation">[];
};

/** Parents who belong together for these children. */
export interface ParentGroup {
  parents: string[];
  children: string[];
}

export interface Links {
  /** Everyone, sorted by ID. An ID begins with the time when it was made, so this is the order in which people were added. */
  people: string[];
  /** The number of the row, from 0 at the top. */
  rowOf: Map<string, number>;
  partnersOf: Map<string, string[]>;
  parentsOf: Map<string, string[]>;
  childrenOf: Map<string, string[]>;
  /** Each child is in one group only: with the birth and genetic parents, or with the others when there are none. */
  groups: ParentGroup[];
  groupOf: Map<string, ParentGroup>;
}

/** Reads the links of a family. The result does not depend on the order in which the server sends them. */
export function readLinks({ people, parentages, unions }: Family): Links {
  const top = people.reduce((least, { generation }) => Math.min(least, generation), Infinity);
  const rowOf = new Map(people.map(({ id, generation }) => [id, generation - top]));
  const ids = [...rowOf.keys()].sort();

  const partners = new Map(ids.map((id) => [id, new Set<string>()]));
  for (const { partnerIds } of unions) {
    const [a = "", b = ""] = partnerIds;
    partners.get(a)?.add(b);
    partners.get(b)?.add(a);
  }

  const parents = new Map(ids.map((id) => [id, new Set<string>()]));
  const birthParents = new Map(ids.map((id) => [id, new Set<string>()]));
  const children = new Map(ids.map((id) => [id, new Set<string>()]));
  for (const { kind, parentId, childId } of parentages) {
    parents.get(childId)?.add(parentId);
    children.get(parentId)?.add(childId);
    if (kind === "birth" || kind === "genetic") birthParents.get(childId)?.add(parentId);
  }

  const groups = new Map<string, ParentGroup>();
  const groupOf = new Map<string, ParentGroup>();
  for (const id of ids) {
    const birth = sorted(birthParents.get(id));
    const together = birth.length > 0 ? birth : sorted(parents.get(id));
    if (together.length === 0) continue;
    const key = together.join(" ");
    const group = groups.get(key) ?? { parents: together, children: [] };
    group.children.push(id);
    groups.set(key, group);
    groupOf.set(id, group);
  }

  return {
    people: ids,
    rowOf,
    partnersOf: sortedValues(partners),
    parentsOf: sortedValues(parents),
    childrenOf: sortedValues(children),
    groups: [...groups.values()],
    groupOf,
  };
}

function sorted(ids: Iterable<string> = []) {
  return [...ids].sort();
}

function sortedValues(sets: Map<string, Set<string>>) {
  return new Map([...sets].map(([id, set]) => [id, sorted(set)]));
}
