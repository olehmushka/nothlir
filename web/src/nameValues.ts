import type { components } from "./api.gen";

type Tree = components["schemas"]["Tree"];
type Name = components["schemas"]["Name"];
type NameForm = components["schemas"]["NameForm"];
type NewNameForm = components["schemas"]["NewNameForm"];

/** What the user typed for one form of a name. */
export interface FormValues {
  language: string;
  givenName: string;
  surname: string;
  /** What the user wrote by hand. Until then it is null, and the full name follows the parts (GEN-040). */
  fullName: string | null;
  /** The parts that the form does not ask for, such as a patronymic from an import. They are kept (GEN-040). */
  otherParts: Pick<NameForm, "prefix" | "patronymic" | "suffix">;
}

/** What the user typed for one name. */
export interface NameValues {
  forms: FormValues[];
  /** The place in the list of the form that the user chose as the original. */
  chosenOriginal: number | null;
}

export function emptyForm(language: string): FormValues {
  return { language, givenName: "", surname: "", fullName: null, otherParts: {} };
}

/** Gives an empty name, with a form for each language of the tree (TRE-009). */
export function emptyName({ mainLanguage, secondLanguage }: Pick<Tree, "mainLanguage" | "secondLanguage">): NameValues {
  return {
    forms: [mainLanguage, secondLanguage].filter((code) => code !== undefined).map(emptyForm),
    chosenOriginal: null,
  };
}

/** Gives the values of a name from the server, so that the user can change them. */
export function valuesOfName({ forms }: Name): NameValues {
  return {
    forms: forms.map(({ language, fullName, givenName = "", surname = "", prefix, patronymic, suffix }) => {
      const parts = { language, givenName, surname, fullName: null, otherParts: { prefix, patronymic, suffix } };
      // A full name that the parts do not give was written by hand, so it must stay (GEN-040).
      return { ...parts, fullName: fullNameOf(parts) === fullName ? null : fullName };
    }),
    chosenOriginal: forms.findIndex(({ original }) => original),
  };
}

/** Takes away one form. The chosen original stays the same form, if it is still there. */
export function withoutForm({ forms, chosenOriginal }: NameValues, index: number): NameValues {
  const chosen = chosenOriginal === null || chosenOriginal === index ? undefined : forms[chosenOriginal];
  const left = forms.filter((_, place) => place !== index);
  return { forms: left, chosenOriginal: chosen === undefined ? null : left.indexOf(chosen) };
}

/** Gives the full name to show. The server makes it from the parts in the same way. */
export function fullNameOf({ givenName, surname, fullName, otherParts }: FormValues): string {
  const { prefix, patronymic, suffix } = otherParts;
  const parts = [prefix, givenName.trim(), patronymic, surname.trim(), suffix];
  return fullName ?? parts.filter((part) => part !== undefined && part !== "").join(" ");
}

export function hasText(form: FormValues): boolean {
  return [form.givenName, form.surname, fullNameOf(form)].some((text) => text.trim() !== "");
}

/** Gives the place of the original: the form that the user chose, or the first one with text. It is -1 when no form has text. */
export function originalOf({ forms, chosenOriginal }: NameValues): number {
  const chosen = chosenOriginal === null ? undefined : forms[chosenOriginal];
  return forms.findIndex(chosen !== undefined && hasText(chosen) ? (form) => form === chosen : hasText);
}

/** Gives the forms for the server. A form where the user typed nothing is left out. */
export function formsToSend(values: NameValues): NewNameForm[] {
  const original = originalOf(values);
  return values.forms.flatMap((form, index) => {
    if (!hasText(form)) {
      return [];
    }
    const texts: Record<string, string | undefined> = {
      ...form.otherParts,
      givenName: form.givenName,
      surname: form.surname,
      fullName: form.fullName ?? "",
    };
    const typed = Object.entries(texts)
      .map(([part, text]) => [part, text?.trim()] as const)
      .filter(([, text]) => text !== undefined && text !== "");
    return [{ language: form.language, original: index === original, ...Object.fromEntries(typed) }];
  });
}
