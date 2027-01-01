import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { client } from "./api";
import type { components } from "./api.gen";
import { ask, type Tree, type TreeError } from "./trees";

export type Person = components["schemas"]["Person"];
export type Name = components["schemas"]["Name"];
export type NameForm = components["schemas"]["NameForm"];
export type SexValue = components["schemas"]["SexValue"];
type NewPerson = components["schemas"]["NewPerson"];

export const sexMessageIds = {
  female: "sex.female",
  male: "sex.male",
  other: "sex.other",
} as const;

const personKey = (treeId: string, personId: string) => ["people", treeId, personId];

export function usePerson(treeId: string, personId: string) {
  return useQuery<Person, TreeError>({
    queryKey: personKey(treeId, personId),
    queryFn: ({ signal }) =>
      ask(signal, (stop) =>
        client.GET("/api/trees/{treeId}/people/{personId}", { params: { path: { treeId, personId } }, signal: stop }),
      ),
  });
}

export function useAddPerson(treeId: string) {
  const queries = useQueryClient();
  return useMutation<Person, TreeError, NewPerson>({
    mutationFn: (person) =>
      ask(undefined, (stop) =>
        client.POST("/api/trees/{treeId}/people", { params: { path: { treeId } }, body: person, signal: stop }),
      ),
    onSuccess: (person) => {
      queries.setQueryData(personKey(treeId, person.id), person);
    },
  });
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

/** Gives the first form that was added in the language (GEN-042), or the original if there is none (ONT-040). */
function formIn({ forms }: Name, language: string): NameForm | undefined {
  return forms.find((form) => form.language === language) ?? forms.find(({ original }) => original);
}
