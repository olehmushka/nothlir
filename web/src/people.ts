import { type InfiniteData, useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { client } from "./api";
import type { components } from "./api.gen";
import { formsToSend, type NameValues } from "./nameValues";
import { ask, deletedPeopleKey, firstPersonKey, peopleListKey, relativesKey, type Tree, type TreeError, treeViewKey } from "./trees";

export type Person = components["schemas"]["Person"];
export type ListedPerson = components["schemas"]["ListedPerson"];
type PeoplePart = components["schemas"]["PeoplePart"];
export type Name = components["schemas"]["Name"];
export type NameForm = components["schemas"]["NameForm"];
export type Relatives = components["schemas"]["Relatives"];
export type SexValue = components["schemas"]["SexValue"];
export type Sex = components["schemas"]["Sex"];
type NewName = components["schemas"]["NewName"];
type NewPerson = components["schemas"]["NewPerson"];
export type NewRelative = components["schemas"]["NewRelative"];
type Union = components["schemas"]["Union"];
export type ParentageKind = components["schemas"]["ParentageKind"];

export const typeMessageIds = {
  birth: "name.birth",
  married: "name.married",
  religious: "name.religious",
} as const;

export const sexMessageIds = {
  female: "sex.female",
  male: "sex.male",
  other: "sex.other",
} as const;

export const kindMessageIds = {
  birth: "relatives.birth",
  genetic: "relatives.genetic",
  adoptive: "relatives.adoptive",
  foster: "relatives.foster",
  step: "relatives.step",
  guardian: "relatives.guardian",
  other: "relatives.other",
} as const satisfies Record<ParentageKind, string>;

export const personKey = (treeId: string, personId: string) => ["people", treeId, personId];

export function usePerson(treeId: string, personId: string) {
  return useQuery<Person, TreeError>({
    queryKey: personKey(treeId, personId),
    queryFn: ({ signal }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/people/{personId}", { params: { path: { treeId, personId } }, signal: stop }),
      ),
  });
}

/** Reads the parents, partners, children, brothers and sisters of a person. */
export function useRelatives(treeId: string, personId: string) {
  return useQuery<Relatives, TreeError>({
    queryKey: [...relativesKey(treeId), personId],
    queryFn: ({ signal }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/people/{personId}/relatives", {
          params: { path: { treeId, personId } },
          signal: stop,
        }),
      ),
  });
}

/** How long a filter waits after a letter: long enough to type the next one, and short enough to feel quick. */
export const filterWaitInMilliseconds = 300;

/** Reads the list of people in parts (GEN-050). With a filter, it has only the people whose name starts so (GEN-051). */
export function usePeople(treeId: string, nameStart: string) {
  return useInfiniteQuery<PeoplePart, TreeError, ListedPerson[], string[], string | undefined>({
    // Each filter has its own key, so a slow answer can't replace the answer to another question.
    queryKey: [...peopleListKey(treeId), nameStart],
    queryFn: ({ signal, pageParam: after }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/people", {
          params: { path: { treeId }, query: { after, ...(nameStart !== "" && { nameStart }) } },
          signal: stop,
        }),
      ),
    initialPageParam: undefined,
    getNextPageParam: ({ next }) => next,
    select: everyoneOnce,
  });
}

/** Another window can move a person to a later part while the list is read. The later part is newer, so it counts. */
function everyoneOnce({ pages }: InfiniteData<PeoplePart>): ListedPerson[] {
  const everyone = new Map<string, ListedPerson>();
  for (const person of pages.flatMap(({ people }) => people)) {
    everyone.delete(person.id);
    everyone.set(person.id, person);
  }
  return [...everyone.values()];
}

/**
 * Gives a function that reads again everything that shows many people of a tree, because names and orders can be old.
 * What is on the page now stays until the answer comes, so the tree does not go away (KIN-027).
 */
export function useForgetViews(treeId: string) {
  const queries = useQueryClient();
  return () => {
    for (const key of [peopleListKey, deletedPeopleKey, firstPersonKey, treeViewKey, relativesKey]) {
      const queryKey = key(treeId);
      queries.removeQueries({ queryKey, type: "inactive" });
      void queries.invalidateQueries({ queryKey });
    }
  };
}

/** Gives a function that forgets a deleted person, when the page does not show them any more. */
export function useForgetPerson(treeId: string) {
  const queries = useQueryClient();
  const forgetViews = useForgetViews(treeId);
  return (personId: string) => {
    queries.removeQueries({ queryKey: personKey(treeId, personId) });
    forgetViews();
  };
}

/** Gives the values of a new person for the server. The name is the one at birth (GEN-041), and both can be left out. */
export function newPerson(name: NameValues, sex: SexValue | null): NewPerson {
  const forms = formsToSend(name);
  return { names: forms.length === 0 ? [] : [{ type: "birth", forms }], ...(sex !== null && { sex }) };
}

export function useAddPerson(treeId: string) {
  const queries = useQueryClient();
  const forgetViews = useForgetViews(treeId);
  return useMutation<Person, TreeError, NewPerson>({
    mutationFn: (person) =>
      ask(undefined, (stop) =>
        client.POST("/api/trees/{treeId}/people", { params: { path: { treeId } }, body: person, signal: stop }),
      ),
    onSuccess: (person) => {
      queries.setQueryData(personKey(treeId, person.id), person);
    },
    // Also after a problem, because the server can save a change and its answer can still get lost.
    onSettled: forgetViews,
  });
}

export interface PersonPath {
  treeId: string;
  personId: string;
}

/** Adds a relative of a person, with all links in one step (GEN-010). If the two are a couple, the error has it (ONT-023). */
export function useAddRelative(path: PersonPath) {
  const queries = useQueryClient();
  const forgetViews = useForgetViews(path.treeId);
  return useMutation<Person, TreeError<Union>, NewRelative>({
    mutationFn: (relative) =>
      ask(undefined, (stop) =>
        client.POST("/api/trees/{treeId}/people/{personId}/relatives", {
          params: { path },
          body: relative,
          signal: stop,
        }),
      ),
    onSuccess: (person) => {
      queries.setQueryData(personKey(path.treeId, person.id), person);
    },
    // Also after a problem, because the server can save a change and its answer can still get lost.
    onSettled: forgetViews,
  });
}

/** Adds a name, or changes the one that the user saw. If that is not the current one, the error has the newer name (MAP-009). */
export function useSaveName(path: PersonPath) {
  return useChangePerson<{ seen: Name | null; values: NewName }, Name>(
    path,
    ({ seen, values }, signal) =>
      seen === null
        ? client.POST("/api/trees/{treeId}/people/{personId}/names", { params: { path }, body: values, signal })
        : client.PUT("/api/trees/{treeId}/people/{personId}/names/{nameId}", {
            params: { path: { ...path, nameId: seen.id } },
            body: { ...values, version: seen.version },
            signal,
          }),
    withName,
  );
}

/** Deletes the name that the user saw. If it is not the current one, the error has the newer name (MAP-009). */
export function useDeleteName(path: PersonPath) {
  return useChangePerson<Name, Name>(
    path,
    ({ id, version }, signal) =>
      client.DELETE("/api/trees/{treeId}/people/{personId}/names/{nameId}", {
        params: { path: { ...path, nameId: id }, query: { version } },
        signal,
      }),
    withName,
  );
}

/** Makes a name the main one (GEN-015). If the choice that the user saw is old, the error has the newer person (MAP-009). */
export function useChooseMainName(path: PersonPath) {
  return useChangePerson<{ seen: Person; nameId: string }, Person>(
    path,
    ({ seen, nameId }, signal) =>
      client.PUT("/api/trees/{treeId}/people/{personId}/main-name", {
        params: { path },
        body: { version: seen.version, nameId },
        signal,
      }),
    (person, newer) => newer ?? person,
  );
}

/** Changes the sex that the user saw, or clears it. If it is not the current one, the error has the newer one (MAP-009). */
export function useChangeSex(path: PersonPath) {
  return useChangePerson<{ seen: Sex | undefined; value: SexValue | null }, Sex>(
    path,
    ({ seen, value }, signal) =>
      client.PUT("/api/trees/{treeId}/people/{personId}/sex", {
        params: { path },
        body: {
          ...(seen !== undefined && { seen: { id: seen.id, version: seen.version } }),
          ...(value !== null && { value }),
        },
        signal,
      }),
    (person, newer) => ({ ...person, sex: newer }),
  );
}

/**
 * Removes all names and the sex that the user saw. The person stays with all links (GEN-025). If something is not the
 * current one, the error has the newer person (MAP-009).
 */
export function useRemoveNamesAndSex(path: PersonPath) {
  return useChangePerson<Person, Person>(
    path,
    ({ names, sex }, signal) =>
      client.POST("/api/trees/{treeId}/people/{personId}/names-and-sex/removal", {
        params: { path },
        body: {
          names: names.map(({ id, version }) => ({ id, version })),
          ...(sex !== undefined && { sex: { id: sex.id, version: sex.version } }),
        },
        signal,
      }),
    (person, newer) => newer ?? person,
  );
}

/** Sends one change of a person, and puts the answer on the page. The last function puts a newer value into the person. */
function useChangePerson<Change, Newer>(
  { treeId, personId }: PersonPath,
  send: (change: Change, signal: AbortSignal) => Promise<{ data?: Person; error?: unknown }>,
  withNewer: (person: Person, newer: Newer | undefined) => Person,
) {
  const queries = useQueryClient();
  const forgetViews = useForgetViews(treeId);
  const queryKey = personKey(treeId, personId);
  return useMutation<Person, TreeError<Newer>, Change>({
    // Changes of one person go one after another, so an older answer can't replace a newer one.
    scope: { id: queryKey.join("/") },
    mutationFn: (change) => ask(undefined, (stop) => send(change, stop)),
    onSuccess: async (person) => {
      // A question that started earlier could bring an older person.
      await queries.cancelQueries({ queryKey });
      queries.setQueryData(queryKey, person);
    },
    onError: async ({ problem, newer }) => {
      if (problem === "changed") {
        await queries.cancelQueries({ queryKey });
        queries.setQueryData<Person>(queryKey, (person) => person && withNewer(person, newer));
      } else if (problem === "notFound") {
        // Another window deleted something, so the page reads what is still there.
        void queries.invalidateQueries({ queryKey });
      }
    },
    onSettled: forgetViews,
  });
}

function withName(person: Person, newer: Name | undefined): Person {
  return { ...person, names: person.names.map((name) => (name.id === newer?.id ? newer : name)) };
}

/** Gives the forms of the name of a person in a list: in the main language of the tree, and then in the second one. */
export function formsOf({ name, secondName }: ListedPerson): NameForm[] {
  return [name, secondName].filter((form) => form !== undefined);
}

/**
 * Gives the forms of the main name to show together: in the main language of the tree, and then in the second one.
 * There is only one when both would be the same form, and none when the person has no name.
 */
export function mainForms({ names, mainNameId }: Person, { mainLanguage, secondLanguage }: Tree): NameForm[] {
  const name = names.find(({ id }) => id === mainNameId);
  if (name === undefined) {
    return [];
  }
  const shown = [mainLanguage, secondLanguage].map((language) => language && formIn(name, language));
  return [...new Set(shown)].filter((form) => typeof form === "object");
}

/** Gives the form that stands for the whole name where there is place for only one. */
export function shownForm(name: Name, { mainLanguage }: Tree): NameForm | undefined {
  return formIn(name, mainLanguage);
}

/** Gives the first form that was added in the language (GEN-042), or the original if there is none (ONT-040). */
function formIn({ forms }: Name, language: string): NameForm | undefined {
  return forms.find((form) => form.language === language) ?? forms.find(({ original }) => original);
}
