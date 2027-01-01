import { type APIRequestContext, expect, type Page } from "@playwright/test";

/** Adds a person with a birth name without the page, for a test that is not about adding them. */
export async function addPerson(
  request: APIRequestContext,
  tree: string,
  names: { ukrainian: string; english: string },
  sex: "female" | "male" = "female",
): Promise<{ id: string }> {
  const forms = [
    { language: "uk", original: true, fullName: names.ukrainian },
    { language: "en", original: false, fullName: names.english },
  ];
  return sendPerson(request, tree, forms, sex);
}

/** Adds a person whose birth name has a given name and a surname. The list is sorted and filtered by these two. */
export async function addPersonWithParts(
  request: APIRequestContext,
  tree: string,
  forms: { ukrainian: [givenName: string, surname: string]; english?: [givenName: string, surname: string] },
  sex?: "female" | "male",
): Promise<{ id: string }> {
  const { ukrainian, english } = forms;
  const both = [
    { language: "uk", original: true, givenName: ukrainian[0], surname: ukrainian[1] },
    ...(english === undefined ? [] : [{ language: "en", original: false, givenName: english[0], surname: english[1] }]),
  ];
  return sendPerson(request, tree, both, sex);
}

async function sendPerson(request: APIRequestContext, tree: string, forms: object[], sex = "female") {
  const answer = await request.post(`/api/trees/${tree}/people`, {
    data: { names: [{ type: "birth", forms }], sex },
  });
  expect(answer.status()).toBe(201);
  return (await answer.json()) as { id: string };
}

/** The part of the page with one name or with the sex. It has the text of its heading. */
export function section(page: Page, heading: string) {
  return page.getByRole("region", { name: heading, exact: true });
}

/** The buttons with the names of the relatives in one group of the panel. Other buttons there change a link. */
export function relativesIn(page: Page, heading: string) {
  return section(page, heading).locator(".relative-name");
}

/** The panel with the chosen person. Its name is in the language of the page. */
export function personPanel(page: Page) {
  return page.getByRole("complementary");
}

/** The name of the chosen person, at the top of the panel. */
export function personHeading(page: Page) {
  return personPanel(page).getByRole("heading", { level: 2 });
}
