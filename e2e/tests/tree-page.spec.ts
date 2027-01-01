import { expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { changeLanguage, english, expectWorkingPage, hebrew, ukrainian } from "./languages";
import { addPerson } from "./people";
import { createTree, newName } from "./trees";

const olena = { ukrainian: "Олена Коваль", english: "Olena Koval" };
const taras = { ukrainian: "Тарас Шевчук", english: "Taras Shevchuk" };

const inMiddle = (page: Page, person: typeof olena) =>
  page.getByRole("main").getByRole("button", { name: `${person.ukrainian} ${person.english}` });

test("KIN-026: a tree opens around its first person, in the middle of a page that fills the window", async ({
  page,
  request,
}) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  await addPerson(request, tree.id, olena);
  await addPerson(request, tree.id, taras);
  await page.goto(`/trees/${tree.id}`);
  await expectWorkingPage(page, english, "tree.family");

  await expect(inMiddle(page, olena)).toBeVisible();
  await expect(inMiddle(page, taras)).toHaveCount(0);
  const window = page.viewportSize() ?? { width: 0, height: 0 };
  const main = await page.getByRole("main").boundingBox();
  const card = await inMiddle(page, olena).boundingBox();
  if (main === null || card === null) {
    throw new Error("The page does not show the tree");
  }
  // The tree has all the height under the line at the top, because the state of the server takes no line.
  expect(Math.round(main.y + main.height)).toBe(window.height);
  expect(main.width).toBe(window.width);
  expect(Math.abs(card.x + card.width / 2 - window.width / 2)).toBeLessThan(2);
  expect(Math.abs(card.y + card.height / 2 - (main.y + main.height / 2))).toBeLessThan(2);
  // The name and the tabs are in one line, and nobody can reach the hidden button of the state.
  const top = await page.getByRole("banner").boundingBox();
  expect(top?.height).toBeLessThan(60);
  await expect(page.getByRole("button", { name: texts["server.askAgain"] })).toBeHidden();

  for (const [tab, heading] of [
    [texts["people.heading"], texts["people.heading"]],
    [texts["tree.settings"], texts["tree.settings"]],
  ] as const) {
    await page.getByRole("link", { name: tab, exact: true }).click();
    await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
    await page.goBack();
    await expect(inMiddle(page, olena)).toBeVisible();
  }
});

test("the button 'back' returns to the person who was in the middle before", async ({ page, request }) => {
  const tree = await createTree(request, newName("Koval"));
  const first = await addPerson(request, tree.id, olena);
  const second = await addPerson(request, tree.id, taras);
  await page.goto(`/trees/${tree.id}?around=${first.id}`);
  await expect(inMiddle(page, olena)).toBeVisible();
  await page.goto(`/trees/${tree.id}?around=${second.id}`);
  await expect(inMiddle(page, taras)).toBeVisible();

  await page.goBack();
  await expect(inMiddle(page, olena)).toBeVisible();
  await expect(inMiddle(page, taras)).toHaveCount(0);
});

test("a problem with the server is shown in a corner over the tree", async ({ page, request }) => {
  const tree = await createTree(request, newName("Koval"));
  await addPerson(request, tree.id, olena);
  await page.route("**/api/health", (route) => route.abort());
  await page.goto(`/trees/${tree.id}`);

  const state = page.getByRole("contentinfo");
  await expect(state.getByText(english.texts["server.noConnection"])).toBeVisible();
  expect((await state.boundingBox())?.width).toBeLessThan(400);
  expect(await page.evaluate(lowContrastTexts)).toEqual([]);
  await page.unroute("**/api/health");
  await state.getByRole("button", { name: english.texts["server.askAgain"] }).click();
  await expect(page.getByRole("status")).toHaveText(english.texts["server.works"]);
  await expect(page.getByRole("button", { name: english.texts["server.askAgain"] })).toBeHidden();
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, ukrainian, hebrew]) {
    test(`KIN-026, MAP-010, MAP-012: an empty tree gets its first person by touch in ${language.name}`, async ({
      page,
      request,
    }) => {
      const { texts } = language;
      const long = "Wolfeschlegelsteinhausenbergerdorff".repeat(2);
      const tree = await createTree(request, `${long} ${newName("Koval")}`);
      await page.goto(`/trees/${tree.id}`);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }
      const expectFits = async () => {
        // The part with the tree can move by itself, so it must not be wider than the screen either.
        const widths = await page.evaluate(() =>
          [document.documentElement, ...document.querySelectorAll("main, header, nav")].map((part) => part.scrollWidth),
        );
        expect(Math.max(...widths)).toBeLessThanOrEqual(360);
        expect(await page.evaluate(lowContrastTexts)).toEqual([]);
        // The name of the tree and the tabs take two short lines.
        expect((await page.getByRole("banner").boundingBox())?.height).toBeLessThan(120);
      };
      await expectWorkingPage(page, language, "people.none");
      await expectFits();

      await page.getByRole("link", { name: texts["people.addFirst"] }).tap();
      await page.getByRole("textbox", { name: texts["name.givenName"], exact: true }).first().fill(long);
      await page.getByRole("button", { name: texts["person.add"] }).tap();

      await expect(page.getByRole("main").getByRole("button", { name: long })).toBeVisible();
      expect(new URL(page.url()).pathname).toBe(`/trees/${tree.id}`);
      await expectWorkingPage(page, language, "tree.family");
      await expectFits();

      // A name that is too long loses its end and not its start, also when it has another direction than the page.
      const title = page.getByRole("banner").getByRole("heading", { level: 1 });
      const start = await title.evaluate((element) => {
        const text = document.createTreeWalker(element, NodeFilter.SHOW_TEXT).nextNode();
        if (text === null) {
          throw new Error("The tree has no name");
        }
        const letter = document.createRange();
        letter.setStart(text, 0);
        letter.setEnd(text, 1);
        return letter.getBoundingClientRect().left - element.getBoundingClientRect().left;
      });
      expect(start).toBeGreaterThanOrEqual(0);

      // The tabs start on the side where the language of the page starts.
      const family = await page.getByRole("link", { name: texts["tree.family"], exact: true }).boundingBox();
      const settings = await page.getByRole("link", { name: texts["tree.settings"], exact: true }).boundingBox();
      expect((family?.x ?? 0) > (settings?.x ?? 0)).toBe(language === hebrew);
    });
  }
});
