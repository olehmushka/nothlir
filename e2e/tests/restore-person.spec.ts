import { type APIRequestContext, expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { addFamily, family } from "./family";
import { changeLanguage, english, hebrew, type Language, ukrainian } from "./languages";
import { addPerson, personHeading, personPanel, relativesIn } from "./people";
import { createTree, newName } from "./trees";

type Person = (typeof family)[keyof typeof family];

const maya = { ukrainian: "Мая Шевчук", english: "Maya Shevchuk" };

const card = (page: Page, person: Person) => page.locator(".person-card", { hasText: person.english });
const notice = (page: Page) => page.locator(".tree-notice");
const rows = (page: Page) => page.getByRole("main").getByRole("listitem");
const restoreIn = (page: Page, { texts }: Language) =>
  notice(page).getByRole("button", { name: texts["restoration.restore"] });

async function addParent(request: APIRequestContext, tree: string, childId: string, parentId: string) {
  const answer = await request.post(`/api/trees/${tree}/people/${childId}/parentages`, {
    data: { parentId, kind: "birth" },
  });
  expect(answer.status()).toBe(201);
}

/** Deletes a person without the page, with all their links. */
async function deletePerson(request: APIRequestContext, tree: string, id: string) {
  const path = `/api/trees/${tree}/people/${id}`;
  const links = (await (await request.get(`${path}/links`)).json()) as Record<"parentages" | "unions", { id: string }[]>;
  const query = new URLSearchParams([...links.parentages, ...links.unions].map((link) => ["linkIds", link.id]));
  expect((await request.delete(`${path}?${query.toString()}`)).status()).toBe(204);
}

async function expectReadable(page: Page) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  expect(await page.evaluate(lowContrastTexts)).toEqual([]);
}

test("the message goes away by itself, but not while the mouse is on it", async ({ page, request }) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  const { id } = await addPerson(request, tree.id, family.ann);
  await addPerson(request, tree.id, family.bob, "male");
  await page.clock.install();
  await page.goto(`/trees/${tree.id}?person=${id}`);
  await personPanel(page).getByRole("button", { name: texts["deletion.ask"] }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: texts["person.delete"], exact: true }).click();
  await notice(page).hover();
  await page.clock.runFor(60_000);
  await expect(notice(page)).toBeVisible();
  await page.mouse.move(5, 5);
  await page.clock.runFor(11_000);
  await expect(notice(page)).toHaveCount(0);
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, ukrainian, hebrew]) {
    const { name, texts } = language;
    const open = async (page: Page, address: string) => {
      await page.goto(address);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }
    };

    test(`GEN-026, MAP-010: Antony comes back by one touch, and later from the list, in ${name}`, async ({
      page,
      request,
    }) => {
      const tree = await createTree(request, newName("Koval"));
      const ids = await addFamily(request, tree.id);
      const expectAntonyWithLinks = async () => {
        await expect(personHeading(page)).toContainText(family.antony.english);
        await expect(relativesIn(page, texts["view.parents"])).toHaveCount(2);
        await expect(relativesIn(page, texts["relatives.partners"])).toHaveCount(1);
        await expect(relativesIn(page, texts["relatives.partners"])).toContainText(family.ann.english);
      };
      await open(page, `/trees/${tree.id}?person=${ids.get("antony") ?? ""}`);

      await test.step("one touch takes the deletion back", async () => {
        await personPanel(page).getByRole("button", { name: texts["deletion.ask"] }).tap();
        const question = page.getByRole("alertdialog");
        await question.getByRole("button", { name: texts["person.delete"], exact: true }).tap();
        await expect(notice(page)).toContainText(family.antony.english);
        await expect(card(page, family.antony)).toHaveCount(0);
        await expect(restoreIn(page, language)).toBeInViewport({ ratio: 1 });
        await expectReadable(page);
        // The message does not lie on the tree, so each card can still be pressed.
        const treeBox = await page.locator(".tree-window").boundingBox();
        const noticeBox = await notice(page).boundingBox();
        expect((treeBox?.y ?? 0) + (treeBox?.height ?? 0)).toBeLessThanOrEqual((noticeBox?.y ?? 0) + 1);
        await restoreIn(page, language).tap();
        await expectAntonyWithLinks();
        await expect(notice(page)).toHaveCount(0);
        await expect(card(page, family.antony)).toHaveCount(1);
      });

      await test.step("the list shows both deleted people, and opens the tree around the restored one", async () => {
        await deletePerson(request, tree.id, ids.get("antony") ?? "");
        await deletePerson(request, tree.id, ids.get("david") ?? "");
        await page.getByRole("link", { name: texts["people.heading"], exact: true }).tap();
        await page.getByRole("link", { name: texts["restoration.heading"] }).tap();
        await expect(rows(page)).toHaveCount(2);
        await expect(rows(page).nth(0)).toContainText(family.david.english);
        await expect(rows(page).nth(1)).toContainText(family.antony.english);
        await expect(rows(page).nth(1)).toContainText(String(new Date().getFullYear()));
        await expectReadable(page);
        await rows(page).nth(1).getByRole("button").tap();
        await expectAntonyWithLinks();
        await expect(page).toHaveURL(new RegExp(`around=${ids.get("antony") ?? ""}`));
      });
    });

    test(`GEN-026, MAP-011: a link that does not come back is named with its reason in ${name}`, async ({
      page,
      request,
    }) => {
      const tree = await createTree(request, newName("Koval"));
      const child = await addPerson(request, tree.id, maya);
      const kevin = await addPerson(request, tree.id, family.kevin, "male");
      const david = await addPerson(request, tree.id, family.david, "male");
      await addParent(request, tree.id, child.id, kevin.id);
      await deletePerson(request, tree.id, kevin.id);
      await addParent(request, tree.id, child.id, david.id);
      await open(page, `/trees/${tree.id}/people/deleted`);
      await rows(page).getByRole("button").tap();

      await expect(personHeading(page)).toContainText(family.kevin.english);
      const lost = notice(page).getByRole("listitem");
      await expect(lost).toHaveCount(1);
      await expect(lost).toContainText(maya.english);
      await expect(lost).toContainText(texts["restoration.secondBirthFather"]);
      await expectReadable(page);
      await notice(page).getByRole("button", { name: texts["view.closePanel"] }).tap();
      await expect(notice(page)).toHaveCount(0);
      await page.reload();
      await expect(personHeading(page)).toContainText(family.kevin.english);
      await expect(notice(page)).toHaveCount(0);

      await page.goto(`/trees/${tree.id}/people/deleted`);
      await expect(page.getByText(texts["restoration.nobody"])).toBeVisible();
    });
  }
});
