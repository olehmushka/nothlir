import { expect, type Locator, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { changeLanguage, english, expectWorkingPage, hebrew, ukrainian } from "./languages";
import { addPerson } from "./people";
import { createTree, newName } from "./trees";

test("ONT-040, MAP-012: in Hebrew, the page of a person goes from right to left, and the names keep their direction", async ({
  page,
  request,
}) => {
  const tree = await createTree(request, newName("Koval"));
  const person = await addPerson(request, tree.id, { ukrainian: "Олена Коваль", english: "Olena Koval" });
  await page.goto(`/trees/${tree.id}/people/${person.id}`);
  await changeLanguage(page, english, hebrew);
  await expectWorkingPage(page, hebrew, "sex.heading");

  const heading = page.getByRole("heading", { level: 1 });
  const first = heading.getByText("Олена Коваль");
  const second = heading.getByText("Olena Koval");
  // The main name comes first, so in Hebrew it is on the right.
  expect((await letterEdges(first)).first).toBeGreaterThan((await letterEdges(second)).last);
  for (const name of [first, second]) {
    const { first: start, last: end } = await letterEdges(name);
    expect(start).toBeLessThan(end);
  }
  const middle = await page.evaluate(() => window.innerWidth / 2);
  expect((await letterEdges(first)).first).toBeGreaterThan(middle);
});

test("TRE-009, GEN-040: a person with a name in two languages can be added with the keyboard only", async ({ page, request }) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  await page.goto(`/trees/${tree.id}/people/new`);
  await expectWorkingPage(page, english, "name.surnameAtBirth");

  // The first field has the focus from the start.
  await page.keyboard.type("Олена");
  await page.keyboard.press("Tab");
  await page.keyboard.type("Коваль");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  await page.keyboard.type("Olena");
  await page.keyboard.press("Tab");
  await page.keyboard.type("Koval");
  await page.keyboard.press("Tab");

  // A third language. After the choice, the focus is in its first field.
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("searchbox")).toBeFocused();
  await page.keyboard.type("hebr");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  const third = page.getByRole("group", { name: "Hebrew" });
  await expect(third.getByRole("textbox", { name: texts["name.givenName"] })).toBeFocused();
  await page.keyboard.type("אולנה");

  // Over the other two fields, the button for a language and the original, to the sex.
  for (let presses = 0; presses < 5; presses++) {
    await page.keyboard.press("Tab");
  }
  await page.keyboard.press("ArrowDown");
  await expect(page.getByRole("radio", { name: texts["sex.female"] })).toBeChecked();
  await page.keyboard.press("Enter");

  const heading = page.getByRole("heading", { level: 1 });
  await expect(heading).toHaveText("Олена Коваль Olena Koval");
  await expect(page.getByText("אולנה")).toBeVisible();
  await expect(page.getByText(texts["sex.female"], { exact: true })).toBeVisible();
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, ukrainian, hebrew]) {
    test(`MAP-010, MAP-011: a person can be added by touch in ${language.name}`, async ({ page, request }) => {
      const { texts } = language;
      const long = "Wolfeschlegelsteinhausenbergerdorff".repeat(2);
      const tree = await createTree(request, newName("Koval"));
      await page.goto(`/trees/${tree.id}/people/new`);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }
      await expectWorkingPage(page, language, "name.surnameAtBirth");

      await page.getByRole("textbox", { name: texts["name.givenName"], exact: true }).first().fill("Олена");
      await page.getByRole("textbox", { name: texts["name.surnameAtBirth"] }).last().fill(long);
      await page.getByRole("button", { name: texts["name.addForm"] }).tap();
      await expect(page.getByRole("searchbox")).toBeVisible();
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
      // The first two are the languages that the form already has.
      await page.getByRole("option").nth(2).tap();
      await expect(page.getByRole("textbox")).toHaveCount(9);

      // The choice of the original holds the long name too.
      await page.getByRole("radio", { name: long }).locator("xpath=ancestor::label").tap();
      await page.getByText(texts["sex.female"], { exact: true }).tap();
      await expect(page.getByRole("radio", { name: long })).toBeChecked();
      await expect(page.getByRole("radio", { name: texts["sex.female"] })).toBeChecked();
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
      expect(await page.evaluate(lowContrastTexts)).toEqual([]);

      await page.getByRole("button", { name: texts["person.add"] }).tap();
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(`Олена ${long}`);
    });
  }
});

/** The left edges of the first and the last letter on the screen. */
function letterEdges(name: Locator) {
  return name.evaluate((element) => {
    const text = element.firstChild;
    const length = text?.textContent?.length ?? 0;
    if (text === null || length === 0) {
      throw new Error("The name has no text");
    }
    const leftOf = (index: number) => {
      const letter = document.createRange();
      letter.setStart(text, index);
      letter.setEnd(text, index + 1);
      return letter.getBoundingClientRect().left;
    };
    return { first: leftOf(0), last: leftOf(length - 1) };
  });
}
