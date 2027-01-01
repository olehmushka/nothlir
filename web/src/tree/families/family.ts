import type { Family } from "../links";

/** A couple or one parent, and their children. The kind is birth when it is left out. */
type Children = { of: string[]; are: string[]; kind?: Family["parentages"][number]["kind"] };

/** Writes a made-up family in a short form. A person's name is also their ID. */
export function family(
  rows: Record<number, string[]>,
  couples: [string, string][],
  children: Children[] = [],
): Family {
  return {
    people: Object.entries(rows).flatMap(([generation, ids]) =>
      ids.map((id) => ({ id, generation: Number(generation) })),
    ),
    unions: couples.map((partnerIds) => ({ id: partnerIds.join("+"), partnerIds })),
    parentages: children.flatMap(({ of, are, kind = "birth" }) =>
      are.flatMap((childId) =>
        of.map((parentId) => ({ id: `${parentId}>${childId}:${kind}`, kind, parentId, childId })),
      ),
    ),
  };
}
