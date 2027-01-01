import type { components } from "./api.gen";

type NewNameForm = components["schemas"]["NewNameForm"];

/** What the user typed for one form of a name. */
export interface FormValues {
  language: string;
  givenName: string;
  surname: string;
  /** What the user wrote by hand. Until then it is null, and the full name follows the parts (GEN-040). */
  fullName: string | null;
}

/** What the user typed for one name. */
export interface NameValues {
  forms: FormValues[];
  /** The place in the list of the form that the user chose as the original. */
  chosenOriginal: number | null;
}

export function emptyForm(language: string): FormValues {
  return { language, givenName: "", surname: "", fullName: null };
}

/** Gives the full name to show. The server makes it from the parts in the same way. */
export function fullNameOf({ givenName, surname, fullName }: FormValues): string {
  return fullName ?? [givenName.trim(), surname.trim()].filter((part) => part !== "").join(" ");
}

export function hasText({ givenName, surname, fullName }: FormValues): boolean {
  return [givenName, surname, fullName ?? ""].some((text) => text.trim() !== "");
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
    const texts = { givenName: form.givenName, surname: form.surname, fullName: form.fullName ?? "" };
    const typed = Object.entries(texts)
      .map(([part, text]) => [part, text.trim()] as const)
      .filter(([, text]) => text !== "");
    return [{ language: form.language, original: index === original, ...Object.fromEntries(typed) }];
  });
}
