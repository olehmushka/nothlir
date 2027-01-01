import { useQuery } from "@tanstack/react-query";

import { client } from "./api";
import type { components } from "./api.gen";
import { ask, firstPersonKey, type TreeError, treeViewKey } from "./trees";

type TreeStart = components["schemas"]["TreeStart"];
type TreeView = components["schemas"]["TreeView"];

/** Asks around whom the tree opens (KIN-026). An empty tree has nobody. */
export function useFirstPerson(treeId: string) {
  return useQuery<TreeStart, TreeError>({
    queryKey: firstPersonKey(treeId),
    queryFn: ({ signal }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/first-person", { params: { path: { treeId } }, signal: stop }),
      ),
  });
}

/** Reads the tree around a person. The problem is "notFound" when they are not in the tree. */
export function useTreeView(treeId: string, personId: string) {
  return useQuery<TreeView, TreeError>({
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
