import { useMutation, useQueryClient } from "@tanstack/react-query";

import { client } from "./api";
import type { components } from "./api.gen";
import { type ParentageKind, type Relatives, useForgetViews } from "./people";
import { ask, relativesKey, TreeError } from "./trees";

export type Parentage = components["schemas"]["Parentage"];
export type Union = components["schemas"]["Union"];
export type UnionKindValue = components["schemas"]["UnionKindValue"];

export const unionKindMessageIds = {
  marriage: "union.marriage",
  civil_partnership: "union.civilPartnership",
  living_together: "union.livingTogether",
} as const satisfies Record<UnionKindValue, string>;

/** Puts a link into the relatives. Without a newer one, the link is taken out. */
type Replace<Link> = (relatives: Relatives, old: Link, newer: Link | undefined) => Relatives;

/** Changes the kind of the link that the user saw (ONT-020). If it is old, the error has the newer link (MAP-009). */
export function useChangeParentage(treeId: string) {
  return useChangeLink<{ seen: Parentage; value: ParentageKind }, Parentage>(
    treeId,
    ({ seen, value }, signal) =>
      client.PUT("/api/trees/{treeId}/people/{personId}/parentages/{parentageId}", {
        params: { path: { treeId, personId: seen.childId, parentageId: seen.id } },
        body: { version: seen.version, kind: value },
        signal,
      }),
    withParentage,
  );
}

/** Deletes the link that the user saw. Both people stay. If it is old, the error has the newer link (MAP-009). */
export function useDeleteParentage(treeId: string) {
  return useChangeLink<{ seen: Parentage }, Parentage>(
    treeId,
    ({ seen }, signal) =>
      client.DELETE("/api/trees/{treeId}/people/{personId}/parentages/{parentageId}", {
        params: { path: { treeId, personId: seen.childId, parentageId: seen.id }, query: { version: seen.version } },
        signal,
      }),
    withParentage,
  );
}

/** Changes the kind that the user saw, or clears it. If it is old, the error has the newer union (MAP-009). */
export function useChangeUnionKind(treeId: string) {
  return useChangeLink<{ seen: Union; value: UnionKindValue | null }, Union>(
    treeId,
    ({ seen: { id, kind }, value }, signal) =>
      client.PUT("/api/trees/{treeId}/unions/{unionId}/kind", {
        params: { path: { treeId, unionId: id } },
        body: {
          ...(kind !== undefined && { seen: { id: kind.id, version: kind.version } }),
          ...(value !== null && { value }),
        },
        signal,
      }),
    withUnion,
  );
}

/** Deletes a couple. The links to their children stay (GEN-012). If the kind is old, the error has the newer union (MAP-009). */
export function useDeleteUnion(treeId: string) {
  return useChangeLink<{ seen: Union }, Union>(
    treeId,
    ({ seen: { id, kind } }, signal) =>
      client.DELETE("/api/trees/{treeId}/unions/{unionId}", {
        params: {
          path: { treeId, unionId: id },
          query: kind === undefined ? {} : { kindId: kind.id, kindVersion: kind.version },
        },
        signal,
      }),
    withUnion,
  );
}

/** Sends one change of a link, and puts the answer on the page at once. The answer to a deletion has no link. */
function useChangeLink<Change extends { seen: Link }, Link>(
  treeId: string,
  send: (change: Change, signal: AbortSignal) => Promise<{ data?: Link; error?: unknown; response: Response }>,
  replace: Replace<Link>,
) {
  const queries = useQueryClient();
  const forgetViews = useForgetViews(treeId);
  const keep = async (old: Link, newer: Link | undefined) => {
    const queryKey = relativesKey(treeId);
    // A question that started earlier could bring an older link.
    await queries.cancelQueries({ queryKey });
    queries.setQueriesData<Relatives>({ queryKey }, (relatives) => relatives && replace(relatives, old, newer));
  };
  return useMutation<{ link?: Link }, TreeError<Link>, Change>({
    mutationFn: (change) =>
      ask(undefined, async (stop) => {
        const { data, error, response } = await send(change, stop);
        return response.ok ? { data: { link: data } } : { error };
      }),
    onSuccess: ({ link }, { seen }) => keep(seen, link),
    onError: async ({ newer }, { seen }) => {
      if (newer !== undefined) {
        await keep(seen, newer);
      }
    },
    // Also after a problem, because the server can save a change and its answer can still get lost.
    onSettled: forgetViews,
  });
}

function withParentage(relatives: Relatives, old: Parentage, newer: Parentage | undefined): Relatives {
  const replaceIn = <Relative extends { parentages: Parentage[] }>(list: Relative[]) =>
    list
      .map((relative) => ({ ...relative, parentages: replaceOne(relative.parentages, old, newer) }))
      .filter(({ parentages }) => parentages.length > 0);
  return {
    ...relatives,
    parents: replaceIn(relatives.parents),
    children: replaceIn(relatives.children).map((child) => ({ ...child, otherParents: replaceIn(child.otherParents) })),
  };
}

function withUnion(relatives: Relatives, old: Union, newer: Union | undefined): Relatives {
  return {
    ...relatives,
    partners: relatives.partners.flatMap((partner) =>
      replaceOne([partner.union], old, newer).map((union) => ({ ...partner, union })),
    ),
  };
}

function replaceOne<Link extends { id: string }>(links: Link[], old: Link, newer: Link | undefined): Link[] {
  return links.flatMap((link) => {
    if (link.id !== old.id) return [link];
    return newer === undefined ? [] : [newer];
  });
}
