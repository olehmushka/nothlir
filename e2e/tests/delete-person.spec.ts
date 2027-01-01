import { type APIRequestContext, expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { addFamily, family } from "./family";
import { changeLanguage, english, hebrew, ukrainian } from "./languages";
import { addPerson, personHeading, personPanel } from "./people";
import { createTree, newName } from "./trees";

type Person = (typeof family)[keyof typeof family];

const maya = { ukrainian: "Мая Коваль", english: "Maya Koval" };

const card = (page: Page, person: Person) => page.locator(".person-card", { hasText: person.english });
const question = (page: Page) => page.getByRole("alertdialog");

async function addChild(request: APIRequestContext, tree: string, parentId: string, child: Person) {
  const { id } = await addPerson(request, tree, child);
  const answer = await request.post(`/api/trees/${tree}/people/${id}/parentages`, { data: { parentId, kind: "birth" } });
  expect(answer.status()).toBe(201);
}

test("MAP-009: when the links changed in another window, the question shows the current ones and asks again", async ({
  page,
  request,
}) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  const ids = await addFamily(request, tree.id);
  await page.goto(`/trees/${tree.id}`);
  await card(page, family.antony).click();
  await personPanel(page).getByRole("button", { name: texts["deletion.ask"] }).click();
  await expect(question(page).getByRole("listitem")).toHaveCount(3);
  const remove = question(page).getByRole("button", { name: texts["person.delete"], exact: true });
  await expect(remove).toBeVisible();
  await addChild(request, tree.id, ids.get("antony") ?? "", maya);
  await remove.click();

  await expect(question(page).getByRole("alert")).toHaveText(texts["deletion.linksChanged"]);
  await expect(question(page).getByRole("listitem")).toHaveCount(4);
  await expect(question(page)).toContainText(maya.english);
  expect(await page.evaluate(lowContrastTexts)).toEqual([]);
  await expect(card(page, family.antony)).toHaveCount(1);
  await remove.click();
  await expect(question(page)).toHaveCount(0);
  await expect(card(page, family.antony)).toHaveCount(0);
  await expect(card(page, family.ann)).toHaveCount(1);
  await expect(page.locator(".person-card:focus")).toHaveCount(1);
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, ukrainian, hebrew]) {
    test(`MAP-010, GEN-017, GEN-025: people are deleted by touch in ${language.name}`, async ({ page, request }) => {
      const { texts } = language;
      const tree = await createTree(request, newName("Koval"));
      await addFamily(request, tree.id);
      const ask = personPanel(page).getByRole("button", { name: texts["deletion.ask"] });
      const remove = question(page).getByRole("button", { name: texts["person.delete"], exact: true });
      const keep = question(page).getByRole("button", { name: texts["deletion.keep"] });
      // On a phone, a part of this family is outside the window at first.
      const showEveryone = () => page.getByRole("button", { name: texts["view.everyone"] }).tap();
      const open = async (person: Person) => {
        await showEveryone();
        await card(page, person).tap();
        await ask.tap();
      };
      const expectReadable = async () => {
        const widths = await question(page).evaluate((part) => [part.scrollWidth, part.clientWidth] as const);
        expect(widths[0]).toBeLessThanOrEqual(widths[1]);
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
        expect(await page.evaluate(lowContrastTexts)).toEqual([]);
      };
      await page.goto(`/trees/${tree.id}`);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }

      await test.step("the question names the three relatives of Antony, and only he is deleted", async () => {
        await open(family.antony);
        await expect(remove).toBeVisible();
        const links = question(page).getByRole("listitem");
        await expect(links).toHaveCount(3);
        for (const { english: name } of [family.ann, family.kevin, family.elizabeth]) {
          await expect(links.filter({ hasText: name })).toHaveCount(1);
        }
        await expect(question(page)).toContainText(texts["deletion.peopleStay"]);
        // Chen and Nicole still connect the two families.
        await expect(keep).toHaveCount(0);
        await expectReadable();
        await remove.tap();
        await expect(personPanel(page)).toHaveCount(0);
        await expect(card(page, family.antony)).toHaveCount(0);
        await expect(page.locator(".person-card:focus")).toHaveCount(1);
        const list = await request.get(`/api/trees/${tree.id}/people`);
        expect(((await list.json()) as { people: unknown[] }).people).toHaveLength(8);
        // Kevin and Elizabeth are more than three links away from Ann now, so they are not in this view.
        await showEveryone();
        await expect(page.locator(".person-card")).toHaveCount(6);
      });

      await test.step("Nicole joins two parts now, and stays without a name", async () => {
        await open(family.nicole);
        await expect(question(page)).toContainText(texts["deletion.pathsLost"]);
        await expectReadable();
        await keep.tap();
        await expect(question(page)).toHaveCount(0);
        await expect(personHeading(page)).toHaveText(texts["name.unknown"]);
        await expect(card(page, family.nicole)).toHaveCount(0);
        await expect(page.locator(".person-card", { hasText: texts["name.unknown"] })).toHaveCount(1);
        await showEveryone();
        await expect(page.locator(".person-card")).toHaveCount(6);
      });

      await test.step("Ann is in the middle, and after her deletion the tree is around a relative", async () => {
        await open(family.ann);
        await remove.tap();
        await expect(personPanel(page)).toHaveCount(0);
        await expect(card(page, family.ann)).toHaveCount(0);
        await expect(page.locator(".person-card:focus")).toContainText("Koval");
      });
    });
  }

  test("MAP-010, GEN-017: a long list of links scrolls, and the answers can be reached", async ({ page, request }) => {
    const { texts } = english;
    const tree = await createTree(request, newName("Koval"));
    const { id } = await addPerson(request, tree.id, family.ann);
    for (let number = 1; number <= 25; number++) {
      await addChild(request, tree.id, id, { ukrainian: `Мая ${String(number)}`, english: `Maya ${String(number)}` });
    }
    await page.goto(`/trees/${tree.id}?person=${id}`);
    await personPanel(page).getByRole("button", { name: texts["deletion.ask"] }).tap();
    await expect(question(page).getByRole("listitem")).toHaveCount(25);
    const keep = question(page).getByRole("button", { name: texts["deletion.keep"] });
    await expect(keep).toBeAttached();

    const box = await page.locator(".react-aria-Modal").boundingBox();
    expect(box?.y).toBeGreaterThanOrEqual(0);
    expect((box?.y ?? 0) + (box?.height ?? 0)).toBeLessThanOrEqual(640);
    await expect(question(page).getByRole("heading")).toBeInViewport();
    await question(page).getByRole("button", { name: texts["person.delete"], exact: true }).tap();
    await expect(question(page)).toHaveCount(0);
    await expect(page.locator(".person-card:focus")).toContainText("Maya");
  });
});
