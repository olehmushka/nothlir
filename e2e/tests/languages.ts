import { expect, type Page } from "@playwright/test";

import en from "../../web/src/messages/en.json" with { type: "json" };
import he from "../../web/src/messages/he.json" with { type: "json" };
import uk from "../../web/src/messages/uk.json" with { type: "json" };

// The texts come from the web client, so a better translation does not break these tests.
export const english = { name: "English", texts: en };
export const ukrainian = { name: "Українська", texts: uk };
export const hebrew = { name: "עברית", texts: he };

export type Language = typeof english;

/** The button in the header. A form of a tree also has buttons for languages, so the header matters. */
export function languageButton(page: Page, language: Language) {
  return page.getByRole("banner").getByRole("button", { name: language.texts["language.label"] });
}

export async function changeLanguage(page: Page, from: Language, to: Language) {
  await languageButton(page, from).click();
  await page.getByRole("option", { name: to.name }).click();
}

/** Checks the page, which shows the given text, after the server has answered, so no text on it changes later. */
export async function expectWorkingPage(page: Page, language: Language, text: keyof typeof en = "home.summary") {
  const { name, texts } = language;
  await expect(languageButton(page, language)).toContainText(name);
  await expect(page.getByText(texts[text], { exact: true }).first()).toBeVisible();
  await expect(page.getByRole("status")).toHaveText(texts["server.works"]);
  await expect(page.getByText(texts["reading.waiting"])).toHaveCount(0);
}
