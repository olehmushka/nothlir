import { queryOptions, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { client } from "./api";
import type { components } from "./api.gen";
import { ask, firstPersonKey, type TreeError, treeViewKey } from "./trees";

type TreeStart = components["schemas"]["TreeStart"];
type FirstPerson = components["schemas"]["FirstPerson"];
type TreeView = components["schemas"]["TreeView"];

/** The question around whom the tree opens (KIN-026). An empty tree has nobody. */
function firstPersonQuestion(treeId: string) {
  return queryOptions<TreeStart, TreeError>({
    queryKey: firstPersonKey(treeId),
    queryFn: ({ signal }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/first-person", { params: { path: { treeId } }, signal: stop }),
      ),
  });
}

export function useFirstPerson(treeId: string) {
  return useQuery(firstPersonQuestion(treeId));
}

/** Gives a function that reads who is first now, and remembers it for the page. */
export function useReadFirstPerson(treeId: string) {
  const queries = useQueryClient();
  return () => queries.query(firstPersonQuestion(treeId));
}

/** Chooses who is first. If the choice that the user saw is old, the error has the newer one (MAP-009). */
export function useChooseFirstPerson(treeId: string) {
  const queries = useQueryClient();
  const queryKey = firstPersonKey(treeId);
  const keep = async (firstPerson: FirstPerson) => {
    // A question that started earlier could bring an older choice.
    await queries.cancelQueries({ queryKey });
    queries.setQueryData<TreeStart>(queryKey, { firstPerson });
  };
  return useMutation<FirstPerson, TreeError<FirstPerson>, FirstPerson>({
    mutationFn: (choice) =>
      ask(undefined, (stop) =>
        client.PUT("/api/trees/{treeId}/first-person", { params: { path: { treeId } }, body: choice, signal: stop }),
      ),
    onSuccess: keep,
    onError: async ({ newer }) => {
      if (newer !== undefined) {
        await keep(newer);
      }
    },
  });
}

/** The question for the tree around a person. The problem is "notFound" when they are not in the tree. */
function treeViewQuestion(treeId: string, personId: string) {
  return queryOptions<TreeView, TreeError>({
    queryKey: [...treeViewKey(treeId), personId],
    queryFn: ({ signal }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/people/{personId}/tree-view", {
          params: { path: { treeId, personId } },
          signal: stop,
        }),
      ),
  });
}

export function useTreeView(treeId: string, personId: string) {
  return useQuery(treeViewQuestion(treeId, personId));
}

/** Gives a function that reads the newest tree around a person, and remembers it for the page. */
export function useReadTreeView(treeId: string) {
  const queries = useQueryClient();
  return (personId: string) => queries.query(treeViewQuestion(treeId, personId));
}
