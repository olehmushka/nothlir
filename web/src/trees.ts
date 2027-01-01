import { QueryClient, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { client, withTimeout } from "./api";
import type { components } from "./api.gen";

export type Tree = components["schemas"]["Tree"];

/** The values of a tree that the user can choose. */
export interface TreeValues {
  name: string;
  mainLanguage: string;
  secondLanguage: string | null;
}

export type TreeProblem =
  | "noConnection"
  | "refused"
  | "badRequest"
  | "notFound"
  | "nameEmpty"
  | "languagesEqual"
  | "nameWithoutForm"
  | "noSharedParent"
  | "notAParent"
  | "ownAncestor"
  | "ownParent"
  | "ownPartner"
  | "parentageExists"
  | "secondBirthFather"
  | "secondBirthMother"
  | "thirdBirthParent"
  | "thirdGeneticParent"
  | "unionExists"
  | "changed";

/** Says why the server did not do what the page asked. */
export class TreeError<Newer = unknown> extends Error {
  constructor(
    readonly problem: TreeProblem,
    /** The current value, when the problem is "changed" or "unionExists". A sex that is unknown now is left out. */
    readonly newer?: Newer,
  ) {
    super(problem);
  }
}

const problems: Partial<Record<string, TreeProblem>> = {
  bad_request: "badRequest",
  not_found: "notFound",
  tree_name_empty: "nameEmpty",
  languages_equal: "languagesEqual",
  name_without_form: "nameWithoutForm",
  no_shared_parent: "noSharedParent",
  not_a_parent: "notAParent",
  own_ancestor: "ownAncestor",
  own_parent: "ownParent",
  own_partner: "ownPartner",
  parentage_exists: "parentageExists",
  second_birth_father: "secondBirthFather",
  second_birth_mother: "secondBirthMother",
  third_birth_parent: "thirdBirthParent",
  third_genetic_parent: "thirdGeneticParent",
};

// Where the answer to an old version has the newer value.
const newerFields: Partial<Record<string, string>> = {
  tree_changed: "tree",
  name_changed: "name",
  main_name_changed: "person",
  sex_changed: "sex",
  first_person_changed: "firstPerson",
  parentage_changed: "parentage",
  union_kind_changed: "union",
  links_changed: "links",
  person_changed: "person",
};

const listKey = ["trees"];
const treeKey = (id: string) => ["trees", id];
/** The start of the keys of all lists of people of a tree, one list for each filter. */
export const peopleListKey = (treeId: string) => ["peopleList", treeId];
export const deletedPeopleKey = (treeId: string) => ["deletedPeople", treeId];
export const firstPersonKey = (treeId: string) => ["firstPerson", treeId];
/** The start of the keys of all views of a tree, one view around each person. */
export const treeViewKey = (treeId: string) => ["treeView", treeId];
/** The start of the keys of the relatives of all people of a tree. */
export const relativesKey = (treeId: string) => ["relatives", treeId];

export function newQueryClient() {
  return new QueryClient({
    defaultOptions: {
      // The server can be on this computer, so the client always tries, even when the browser has no network.
      // It does not try again by itself, because the user should see a problem at once.
      queries: { networkMode: "always", retry: false },
      mutations: { networkMode: "always" },
    },
  });
}

export function useTrees() {
  return useQuery<Tree[], TreeError>({
    queryKey: listKey,
    queryFn: async ({ signal }) => (await ask(signal, (stop) => client.GET("/api/trees", { signal: stop }))).trees,
  });
}

export function useTree(id: string) {
  return useQuery<Tree, TreeError>({
    queryKey: treeKey(id),
    queryFn: ({ signal }) =>
      ask(signal, (stop) => client.GET("/api/trees/{treeId}", { params: { path: { treeId: id } }, signal: stop })),
  });
}

export function useCreateTree() {
  const keep = useKeepTree();
  return useMutation<Tree, TreeError, TreeValues>({
    mutationFn: (values) =>
      ask(undefined, (stop) => client.POST("/api/trees", { body: toMessage(values), signal: stop })),
    onSuccess: keep,
  });
}

/** Changes the tree that the user saw. If it is not the current one, the error has the newer tree (MAP-009). */
export function useChangeTree() {
  const keep = useKeepTree();
  return useMutation<Tree, TreeError<Tree>, { seen: Tree; values: TreeValues }>({
    mutationFn: ({ seen, values }) =>
      ask(undefined, (stop) =>
        client.PUT("/api/trees/{treeId}", {
          params: { path: { treeId: seen.id } },
          body: { ...toMessage(values), version: seen.version },
          signal: stop,
        }),
      ),
    onSuccess: keep,
    onError: async ({ newer }) => {
      if (newer !== undefined) {
        await keep(newer);
      }
    },
  });
}

export function valuesOf({ name, mainLanguage, secondLanguage }: Tree): TreeValues {
  return { name, mainLanguage, secondLanguage: secondLanguage ?? null };
}

function toMessage({ name, mainLanguage, secondLanguage }: TreeValues) {
  return { name, mainLanguage, ...(secondLanguage !== null && { secondLanguage }) };
}

/** Gives a function that puts a tree from the server on all pages. */
function useKeepTree() {
  const queries = useQueryClient();
  return async (tree: Tree) => {
    // A question that started earlier could bring an older tree.
    await queries.cancelQueries({ queryKey: treeKey(tree.id) });
    queries.setQueryData(treeKey(tree.id), tree);
    // The list could still have the old name, so the next page reads it again.
    queries.removeQueries({ queryKey: listKey, exact: true });
    // The languages of the tree decide which names the list of people and the tree view show, and in which order.
    void queries.resetQueries({ queryKey: peopleListKey(tree.id) });
    void queries.resetQueries({ queryKey: deletedPeopleKey(tree.id) });
    void queries.resetQueries({ queryKey: treeViewKey(tree.id) });
    void queries.resetQueries({ queryKey: relativesKey(tree.id) });
  };
}

/** Sends a question and gives the answer, or throws a TreeError with the reason. */
export async function ask<T>(
  signal: AbortSignal | undefined,
  send: (signal: AbortSignal) => Promise<{ data?: T; error?: unknown }>,
): Promise<T> {
  const answer = await withTimeout(signal, send).catch(() => {
    throw new TreeError("noConnection");
  });
  if (answer.data !== undefined) {
    return answer.data;
  }
  throw toTreeError(answer.error);
}

function toTreeError(error: unknown): TreeError {
  // Something else than our server can answer too, and then there is no code.
  if (typeof error !== "object" || error === null || !("code" in error)) {
    return new TreeError("noConnection");
  }
  const code = String(error.code);
  if (code === "union_exists") {
    return new TreeError("unionExists", (error as Record<string, unknown>).union);
  }
  const field = newerFields[code];
  if (field !== undefined) {
    return new TreeError("changed", (error as Record<string, unknown>)[field]);
  }
  return new TreeError(problems[code] ?? "refused");
}
