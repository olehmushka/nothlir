import { type InfiniteData, useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";

import { client } from "./api";
import type { components } from "./api.gen";
import { personKey, useForgetViews } from "./people";
import { ask, deletedPeopleKey, type TreeError } from "./trees";

type DeletedPerson = components["schemas"]["DeletedPerson"];
type DeletedPeoplePart = components["schemas"]["DeletedPeoplePart"];
/** A person who is back in the tree, and the links that did not come back with them. */
export type Restored = components["schemas"]["RestoredPerson"];

/** Reads the list of deleted people in parts (GEN-026). The newest deletion is the first one. */
export function useDeletedPeople(treeId: string) {
  return useInfiniteQuery<DeletedPeoplePart, TreeError, DeletedPerson[], string[], string | undefined>({
    queryKey: deletedPeopleKey(treeId),
    queryFn: ({ signal, pageParam: after }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/deleted-people", {
          params: { path: { treeId }, query: { after } },
          signal: stop,
        }),
      ),
    initialPageParam: undefined,
    getNextPageParam: ({ next }) => next,
    select: everyoneOnce,
  });
}

/** Another window can restore and delete a person again while the list is read, and then they are in two parts. */
function everyoneOnce({ pages }: InfiniteData<DeletedPeoplePart>): DeletedPerson[] {
  return [...new Map(pages.flatMap(({ people }) => people).map((one) => [one.person.id, one])).values()];
}

/** Restores a deleted person with their links (GEN-026). It gets the ID of the person. */
export function useRestorePerson(treeId: string) {
  const queries = useQueryClient();
  const forgetViews = useForgetViews(treeId);
  return useMutation<Restored, TreeError, string>({
    mutationFn: (personId) =>
      ask(undefined, (stop) =>
        client.POST("/api/trees/{treeId}/deleted-people/{personId}/restoration", {
          params: { path: { treeId, personId } },
          signal: stop,
        }),
      ),
    onSuccess: ({ person }) => {
      queries.setQueryData(personKey(treeId, person.id), person);
    },
    // Also after a problem, because the server can save a change and its answer can still get lost.
    onSettled: forgetViews,
  });
}

const restoredName = "restored";

/** Goes with the address of the tree after a person is restored from the list, so that the tree can name the lost links. */
export function restoredState(restored: Restored) {
  return { [restoredName]: restored };
}

export function restoredIn(state: unknown): Restored | undefined {
  return typeof state === "object" && state !== null && restoredName in state
    ? (state[restoredName] as Restored)
    : undefined;
}
