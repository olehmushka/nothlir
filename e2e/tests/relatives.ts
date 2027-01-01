import { type APIRequestContext, expect, type Page } from "@playwright/test";

import type { family } from "./family";
import { english, type Language } from "./languages";
import { personPanel } from "./people";

export type Person = (typeof family)[keyof typeof family];
export type Text = keyof typeof english.texts;

export const nameOf = ({ ukrainian, english }: Person) => `${ukrainian} ${english}`;
export const card = (page: Page, person: Person) => page.locator(".person-card", { hasText: person.english });
export const button = (page: Page, { texts }: Language, text: Text) =>
  page.getByRole("button", { name: texts[text], exact: true });
/** A choice in the form. Its circle is hidden from the pointer, so a user presses the text. */
export const choice = (page: Page, name: string) => personPanel(page).getByText(name, { exact: true });

/** Types a given name and a surname in both languages. The list of people is filtered by these two (GEN-051). */
export async function typeName(page: Page, { ukrainian, english: inEnglish }: Person) {
  const { texts } = english;
  for (const [index, name] of [ukrainian, inEnglish].entries()) {
    const [givenName = "", surname = ""] = name.split(" ");
    await page.getByRole("textbox", { name: texts["name.givenName"], exact: true }).nth(index).fill(givenName);
    await page.getByRole("textbox", { name: texts["name.surnameAtBirth"], exact: true }).nth(index).fill(surname);
  }
}

/** Finds someone who is in the tree by the start of a name, and chooses them in the form. */
export async function chooseInTree(page: Page, language: Language, nameStart: string, person: Person) {
  const { texts } = language;
  await choice(page, texts["relative.inTree"]).click();
  await personPanel(page).getByRole("searchbox", { name: texts["people.find"] }).fill(nameStart);
  const rows = personPanel(page).getByRole("option");
  await expect(rows).toHaveText([nameOf(person)]);
  await rows.click();
  await expect(button(page, language, "relative.chooseOther")).toBeFocused();
}

/** Reads the people and the links around a person without the page. */
export async function viewAround(request: APIRequestContext, tree: string, person: string) {
  const answer = await request.get(`/api/trees/${tree}/people/${person}/tree-view`);
  expect(answer.status()).toBe(200);
  return (await answer.json()) as { people: object[]; parentages: object[]; unions: object[] };
}
