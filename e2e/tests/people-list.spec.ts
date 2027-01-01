import { expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { changeLanguage, english, expectWorkingPage, hebrew, ukrainian } from "./languages";
import { addPersonWithParts } from "./people";
import { createTree, newName } from "./trees";

const rows = (page: Page) => page.getByRole("listbox").getByRole("option");

test("GEN-050: a long list loads more people while the user moves down, and draws only the visible rows", async ({
  page,
  request,
}) => {
  const tree = await createTree(request, newName("Koval"));
  // The server gives 100 people in one part. Ten requests at a time keep this short.
  const numbers = Array.from({ length: 230 }, (_, index) => String(index + 1).padStart(3, "0"));
  for (let start = 0; start < numbers.length; start += 10) {
    await Promise.all(
      numbers
        .slice(start, start + 10)
        .map((number) => addPersonWithParts(request, tree.id, { ukrainian: ["Олена", `Коваль${number}`] })),
    );
  }
  await page.goto(`/trees/${tree.id}/people`);
  await expect(rows(page).first()).toHaveText("Олена Коваль001");

  const last = page.getByRole("option", { name: "Коваль230" });
  await expect(async () => {
    await page.mouse.wheel(0, 3000);
    await expect(last).toBeInViewport({ timeout: 100 });
  }).toPass({ timeout: 20_000 });
  expect(await rows(page).count()).toBeLessThan(60);
  await expect(page.getByRole("searchbox")).toBeInViewport();

  // The page of the person starts at its top, and "back" returns to the same place in the list.
  await last.click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Олена Коваль230");
  expect(await page.evaluate(() => window.scrollY)).toBe(0);
  await page.goBack();
  await expect(last).toBeInViewport();
});

test("a person can be found and opened with the keyboard only", async ({ page, request }) => {
  const tree = await createTree(request, newName("Koval"));
  await addPersonWithParts(request, tree.id, { ukrainian: ["Олена", "Коваль"] });
  await addPersonWithParts(request, tree.id, { ukrainian: ["Тарас", "Шевчук"] });
  await addPersonWithParts(request, tree.id, { ukrainian: ["Ганна", "Шевчук"] });
  await page.goto(`/trees/${tree.id}/people`);
  await expect(rows(page)).toHaveCount(3);

  await page.getByRole("searchbox").focus();
  await page.keyboard.type("шев");
  await expect(rows(page)).toHaveText(["Ганна Шевчук", "Тарас Шевчук"]);
  await page.keyboard.press("Tab");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");

  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Тарас Шевчук");
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, ukrainian, hebrew]) {
    test(`GEN-051, MAP-010, MAP-012: a person can be found by touch in ${language.name}`, async ({ page, request }) => {
      const { texts } = language;
      const long = "Wolfeschlegelsteinhausenbergerdorff".repeat(2);
      const tree = await createTree(request, newName("Koval"));
      await addPersonWithParts(request, tree.id, { ukrainian: ["Олена", "Коваль"], english: ["Olena", "Koval"] });
      await addPersonWithParts(request, tree.id, { ukrainian: ["Тарас", "Шевчук"], english: ["Taras", long] });
      await page.goto(`/trees/${tree.id}`);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }
      await page.getByRole("link", { name: texts["people.heading"], exact: true }).tap();
      await expectWorkingPage(page, language, "people.find");

      await expect(rows(page)).toHaveText(["Олена Коваль Olena Koval", `Тарас Шевчук Taras ${long}`]);
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
      expect(await page.evaluate(lowContrastTexts)).toEqual([]);
      // No row lies on the next one, also when a long name takes many lines.
      const boxes = await rows(page).evaluateAll((all) => all.map((row) => row.getBoundingClientRect().toJSON()));
      expect(boxes[0].bottom).toBeLessThanOrEqual(boxes[1].top + 1);
      expect(boxes[1].right).toBeLessThanOrEqual(360);

      // The names start on the side where the language of the page starts.
      const name = await rows(page).first().getByText("Олена Коваль").boundingBox();
      expect((name?.x ?? 0) > 180).toBe(language === hebrew);

      await page.getByRole("searchbox").fill("zzz");
      await expect(page.getByText(texts["people.noneFound"])).toBeVisible();
      await page.getByRole("searchbox").fill("KOV");
      await expect(rows(page)).toHaveText(["Олена Коваль Olena Koval"]);
      await rows(page).first().tap();
      await expect(page.getByRole("heading", { level: 1 })).toHaveText("Олена Коваль Olena Koval");

      await page.goBack();
      await expect(page.getByRole("searchbox")).toHaveValue("KOV");
      await expect(rows(page)).toHaveCount(1);
    });
  }
});
