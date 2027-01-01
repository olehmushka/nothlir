import { expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { changeLanguage, english, expectWorkingPage, hebrew, ukrainian } from "./languages";
import { addPerson, section } from "./people";
import { createTree, newName } from "./trees";

const names = { ukrainian: "Олена Коваль", english: "Olena Koval" };

test("MAP-009: of two windows that change one name, the second sees the newer value next to its own", async ({
  page,
  context,
  request,
}) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  const person = await addPerson(request, tree.id, names);
  const other = await context.newPage();
  const fullName = (window: Page) =>
    window.getByRole("group", { name: "English" }).getByRole("textbox", { name: texts["name.fullName"] });
  for (const window of [page, other]) {
    await window.goto(`/trees/${tree.id}/people/${person.id}`);
    await section(window, texts["name.birth"]).getByRole("button", { name: texts["person.change"] }).click();
  }
  await fullName(page).fill("Olena Mine");
  await fullName(other).fill("Olena Newer");
  await other.getByRole("button", { name: texts["tree.save"] }).click();
  await expect(other.getByRole("heading", { level: 1 })).toContainText("Olena Newer");
  await page.getByRole("button", { name: texts["tree.save"] }).click();

  await expect(page.getByRole("alert")).toContainText("Olena Newer");
  await expect(fullName(page)).toHaveValue("Olena Mine");
  expect(await page.evaluate(lowContrastTexts)).toEqual([]);
  await other.reload();
  await expect(other.getByRole("heading", { level: 1 })).toContainText("Olena Newer");

  await page.getByRole("button", { name: texts["tree.save"] }).click();
  await expect(page.getByRole("heading", { level: 1 })).toContainText("Olena Mine");
});

test("after a name is deleted with the keyboard, the focus is on the button that adds one", async ({ page, request }) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  const person = await addPerson(request, tree.id, names);
  await page.goto(`/trees/${tree.id}/people/${person.id}`);
  await section(page, texts["name.birth"]).getByRole("button", { name: texts["person.delete"] }).press("Enter");
  await page.getByRole("alertdialog").getByRole("button", { name: texts["person.delete"] }).press("Enter");

  await expect(page.getByRole("heading", { level: 1 })).toHaveText(texts["name.unknown"]);
  await expect(page.getByRole("button", { name: texts["name.add"] })).toBeFocused();
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, ukrainian, hebrew]) {
    test(`MAP-010, MAP-011: a person can be changed by touch in ${language.name}`, async ({ page, request }) => {
      const { texts } = language;
      const long = "Wolfeschlegelsteinhausenbergerdorff".repeat(2);
      const tree = await createTree(request, newName("Koval"));
      const person = await addPerson(request, tree.id, names);
      const heading = page.getByRole("heading", { level: 1 });
      const save = page.getByRole("button", { name: texts["tree.save"] });
      const expectReadable = async () => {
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
        expect(await page.evaluate(lowContrastTexts)).toEqual([]);
      };
      await page.goto(`/trees/${tree.id}/people/${person.id}`);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }
      await expectWorkingPage(page, language, "sex.heading");

      // Add a married name.
      await page.getByRole("button", { name: texts["name.add"], exact: true }).tap();
      await page.getByText(texts["name.married"], { exact: true }).tap();
      await page.getByRole("textbox", { name: texts["name.surnameAfterMarriage"] }).first().fill(long);
      await expectReadable();
      await save.tap();
      const married = section(page, texts["name.married"]);
      await expect(married.getByText(long)).toBeVisible();

      // Add a form, choose it as the original, and remove the other one.
      await married.getByRole("button", { name: texts["person.change"] }).tap();
      await page.getByRole("button", { name: texts["name.addForm"] }).tap();
      await page.getByRole("option").first().tap();
      await page.getByRole("textbox", { name: texts["name.givenName"], exact: true }).last().fill("Olena");
      await page.getByRole("radio", { name: "Olena" }).locator("xpath=ancestor::label").tap();
      await expect(page.getByRole("radio", { name: "Olena" })).toBeChecked();
      await expectReadable();
      await save.tap();
      await expect(married.getByRole("definition")).toHaveText([long, "Olena"]);
      await married.getByRole("button", { name: texts["person.change"] }).tap();
      await page.getByRole("button", { name: texts["name.removeForm"] }).last().tap();
      await save.tap();
      await expect(married.getByRole("definition")).toHaveText([long]);

      // Choose the main name.
      await married.getByRole("button", { name: texts["name.makeMain"] }).tap();
      await expect(heading).toHaveText(long);
      await expectReadable();

      // Change the sex.
      const sex = section(page, texts["sex.heading"]);
      await sex.getByRole("button", { name: texts["person.change"] }).tap();
      await page.getByText(texts["sex.other"], { exact: true }).tap();
      await save.tap();
      await expect(sex.getByText(texts["sex.other"], { exact: true })).toBeVisible();

      // Delete the name.
      await married.getByRole("button", { name: texts["person.delete"] }).tap();
      const question = page.getByRole("alertdialog");
      await expect(question).toContainText(long);
      await expectReadable();
      const width = await question.evaluate((element) => [element.scrollWidth, element.clientWidth] as const);
      expect(width[0]).toBeLessThanOrEqual(width[1]);
      await question.getByRole("button", { name: texts["person.delete"] }).tap();
      await expect(heading).toHaveText("Олена Коваль Olena Koval");
      await expect(married).toHaveCount(0);
    });
  }
});
