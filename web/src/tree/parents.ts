import type { Family, Links, ParentGroup } from "./links";

/**
 * Finds the parents who share a line to a child (ONT-020). Unlike in `Links`, a child can be in more than one group.
 *
 * Parents with the same kind of link belong together, and birth and genetic count as one kind. When there are more than
 * two of them, each couple is a pair. Someone who is left over makes a pair with a partner who is a parent of this
 * child too, such as a step parent.
 */
export function findParentGroups({ people, rowOf, partnersOf }: Links, parentages: Family["parentages"]) {
  const groups = new Map<string, ParentGroup>();
  for (const child of people) {
    const links = parentages.filter(({ childId, parentId }) => childId === child && rowOf.has(parentId));
    const found = new Map(groupsOfChild(links, partnersOf).map((parents) => [parents.join(" "), parents]));
    for (const [key, parents] of found) {
      // A single parent who is also in a pair needs no second line.
      const isInLarger = [...found.values()].some(
        (other) => other.length > parents.length && parents.every((id) => other.includes(id)),
      );
      if (isInLarger) continue;
      const group = groups.get(key) ?? { parents, children: [] };
      group.children.push(child);
      groups.set(key, group);
    }
  }
  return [...groups].sort(([a], [b]) => (a < b ? -1 : 1)).map(([, group]) => group);
}

function groupsOfChild(links: Family["parentages"], partnersOf: Links["partnersOf"]): string[][] {
  const all = new Set(links.map(({ parentId }) => parentId));
  const sets = new Map<string, Set<string>>();
  for (const { kind, parentId } of links) {
    // Two step parents are the partners of two different parents, so they never belong together.
    const key = kind === "genetic" ? "birth" : kind === "step" ? `step ${parentId}` : kind;
    sets.set(key, (sets.get(key) ?? new Set()).add(parentId));
  }

  return [...sets].flatMap(([kind, set]) => {
    const couplesIn = (id: string, others: Set<string>) =>
      (partnersOf.get(id) ?? []).filter((partner) => others.has(partner)).map((partner) => [id, partner].sort());
    const groups: string[][] = [];
    const left: string[] = [];
    for (const id of [...set].sort()) {
      const couples = couplesIn(id, set);
      if (couples.length > 0) groups.push(...couples);
      else left.push(id);
    }
    const together: string[] = [];
    for (const id of left) {
      // Two birth parents belong together, even when one of them has a partner who is a step parent.
      const couples = kind === "birth" && left.length > 1 ? [] : couplesIn(id, all);
      if (couples.length > 0) groups.push(...couples);
      else together.push(id);
    }
    if (together.length > 0) groups.push(together);
    return groups;
  });
}
