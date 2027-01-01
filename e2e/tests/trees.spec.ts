import { expect, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { changeLanguage, english, expectWorkingPage, hebrew, ukrainian } from "./languages";
import { createTree, newName } from "./trees";

const { texts } = english;

test("TRE-009: a created tree is still in the list after the page is loaded again", async ({ page }) => {
  const name = newName("Koval");
  await page.goto("/");
  await page.getByRole("link", { name: /^Create/ }).click();
  await page.getByRole("textbox", { name: texts["tree.name"] }).fill(name);
  await page.getByRole("button", { name: texts["tree.secondLanguage"] }).click();
  await page.getByRole("searchbox").fill("hebr");
  await page.getByRole("option", { name: "Hebrew" }).click();
  await page.getByRole("button", { name: texts["trees.create"] }).click();
  await expect(page.getByRole("heading", { name })).toBeVisible();

  await page.goto("/");
  await page.reload();
  await page.getByRole("link", { name }).click();

  await expect(page.getByRole("heading", { name })).toBeVisible();
  await page.getByRole("link", { name: texts["tree.settings"] }).click();
  await expect(page.getByRole("button", { name: texts["tree.mainLanguage"] })).toContainText("Ukrainian");
  await expect(page.getByRole("button", { name: texts["tree.secondLanguage"] })).toContainText("Hebrew");
});

test("MAP-009: of two windows that change one tree, the second sees the newer name and keeps its own", async ({
  page,
  context,
  request,
}) => {
  const { id } = await createTree(request, newName("Koval"));
  const other = await context.newPage();
  const field = page.getByRole("textbox", { name: texts["tree.name"] });
  const otherField = other.getByRole("textbox", { name: texts["tree.name"] });
  await page.goto(`/trees/${id}/settings`);
  await other.goto(`/trees/${id}/settings`);
  await field.fill("Mine");

  await otherField.fill("Newer");
  await other.getByRole("button", { name: texts["tree.save"] }).click();
  await expect(other.getByText(texts["tree.saved"])).toBeVisible();
  await page.getByRole("button", { name: texts["tree.save"] }).click();

  await expect(page.getByRole("alert")).toContainText("Newer");
  await expect(field).toHaveValue("Mine");
  expect(await page.evaluate(lowContrastTexts)).toEqual([]);
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  test("MAP-010, MAP-011: a tree can be created by touch in any language", async ({ page }) => {
    await page.goto("/trees/new");

    let current = english;
    for (const next of [english, ukrainian, hebrew]) {
      if (next !== current) {
        await changeLanguage(page, current, next);
      }
      current = next;
      await expectWorkingPage(page, next, "tree.name");
      const name = newName("Levi");
      await page.getByRole("textbox", { name: next.texts["tree.name"] }).fill(name);
      await page.getByRole("button", { name: next.texts["tree.secondLanguage"] }).tap();
      await expect(page.getByRole("searchbox")).toBeVisible();
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
      expect(await page.evaluate(lowContrastTexts)).toEqual([]);
      await page.getByRole("option", { name: next.texts["tree.noSecondLanguage"] }).tap();
      await page.getByRole("button", { name: next.texts["trees.create"] }).tap();
      await expect(page.getByRole("heading", { name })).toBeVisible();
      await page.goto("/trees/new");
    }
  });
});
