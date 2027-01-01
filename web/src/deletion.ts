import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { client } from "./api";
import type { components } from "./api.gen";
import { type ListedPerson, type PersonPath, useForgetViews } from "./people";
import { ask, type TreeError } from "./trees";

export type Links = components["schemas"]["Links"];
type Paths = components["schemas"]["Paths"];

/** A link that a deletion would cost, and what the other person is to the deleted one. */
export type LostLink = { id: string; person: ListedPerson | undefined; personId: string } & (
  | { role: "parent" | "child"; kind: components["schemas"]["ParentageKind"] }
  | { role: "partner"; kind: components["schemas"]["UnionKindValue"] | undefined }
);

// Each question reads them again. While it is open, nothing replaces what the user reads, except an answer to the user.
const onlyForOneQuestion = { gcTime: 0, staleTime: Infinity };

const linksKey = ({ treeId, personId }: PersonPath) => ["lostLinks", treeId, personId];
const pathsKey = ({ treeId, personId }: PersonPath) => ["pathsAfterDeletion", treeId, personId];

/** Reads the links that are lost when the person is deleted (GEN-017). */
export function useLostLinks(path: PersonPath) {
  return useQuery<Links, TreeError>({
    ...onlyForOneQuestion,
    queryKey: linksKey(path),
    queryFn: ({ signal }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/people/{personId}/links", { params: { path }, signal: stop }),
      ),
  });
}

/** Asks if some people lose their path to each other when the person is deleted (GEN-025). */
export function usePathsAfterDeletion(path: PersonPath) {
  return useQuery<Paths, TreeError>({
    ...onlyForOneQuestion,
    queryKey: pathsKey(path),
    queryFn: ({ signal }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/people/{personId}/paths", { params: { path }, signal: stop }),
      ),
  });
}

/**
 * Deletes a person with the links that the user saw (GEN-017). If these are not the current ones, the error has the newer
 * links, and the question shows them (MAP-009). The deletion is finished when the page shows the tree without the person.
 */
export function useDeletePerson(path: PersonPath, showWithout: (seen: Links) => Promise<void>) {
  const queries = useQueryClient();
  const forgetViews = useForgetViews(path.treeId);
  return useMutation<unknown, TreeError<Links>, Links>({
    mutationFn: ({ parentages, unions }) =>
      ask(undefined, async (stop) => {
        const linkIds = [...parentages, ...unions].map(({ id }) => id);
        const { error, response } = await client.DELETE("/api/trees/{treeId}/people/{personId}", {
          params: { path, query: linkIds.length === 0 ? {} : { linkIds } },
          signal: stop,
        });
        return response.ok ? { data: true } : { error };
      }),
    onSuccess: (_, seen) => showWithout(seen),
    onError: ({ newer }) => {
      if (newer !== undefined) {
        queries.setQueryData(linksKey(path), newer);
        // With other links, other people can lose their path.
        void queries.resetQueries({ queryKey: pathsKey(path) });
      }
      // Also without an answer, because the server can delete the person and its answer can still get lost.
      forgetViews();
    },
  });
}

/** Gives the links in the order of the panel: parents, partners and children. */
export function lostLinksOf({ people, parentages, unions }: Links, personId: string): LostLink[] {
  const byId = new Map(people.map((person) => [person.id, person]));
  const linkTo = (id: string, otherId: string) => ({ id, personId: otherId, person: byId.get(otherId) });
  return [
    ...parentages
      .filter(({ childId }) => childId === personId)
      .map(({ id, parentId, kind }) => ({ ...linkTo(id, parentId), role: "parent" as const, kind })),
    ...unions.map(({ id, partnerIds, kind }) => ({
      ...linkTo(id, partnerIds.find((partnerId) => partnerId !== personId) ?? ""),
      role: "partner" as const,
      kind: kind?.value,
    })),
    ...parentages
      .filter(({ parentId }) => parentId === personId)
      .map(({ id, childId, kind }) => ({ ...linkTo(id, childId), role: "child" as const, kind })),
  ];
}
