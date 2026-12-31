import { expect, type Page } from "@playwright/test";

import en from "../../web/src/messages/en.json" with { type: "json" };
import he from "../../web/src/messages/he.json" with { type: "json" };
import uk from "../../web/src/messages/uk.json" with { type: "json" };

// The texts come from the web client, so a better translation does not break these tests.
export const english = { name: "English", texts: en };
export const ukrainian = { name: "Українська", texts: uk };
export const hebrew = { name: "עברית", texts: he };

export type Language = typeof english;

export async function changeLanguage(page: Page, from: Language, to: Language) {
  await page.getByRole("button", { name: from.texts["language.label"] }).click();
  await page.getByRole("option", { name: to.name }).click();
}

/** Checks the page, which shows the given text, after the server has answered, so no text on it changes later. */
export async function expectWorkingPage(page: Page, { name, texts }: Language, text: keyof typeof en = "home.summary") {
  await expect(page.getByRole("button", { name: texts["language.label"] })).toContainText(name);
  await expect(page.getByText(texts[text])).toBeVisible();
  await expect(page.getByRole("status")).toHaveText(texts["server.works"]);
}
