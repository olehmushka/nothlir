import { expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { addFamily, family } from "./family";
import { changeLanguage, english, hebrew, ukrainian } from "./languages";
import { personHeading, personPanel, relativesIn, section } from "./people";
import { createTree, newName } from "./trees";

type Person = (typeof family)[keyof typeof family];

const card = (page: Page, person: Person) => page.locator(".person-card", { hasText: person.english });
const row = (page: Page, heading: string, person: Person) =>
  section(page, heading).getByRole("listitem").filter({ hasText: person.english });

test("MAP-009: of two windows that change one link, the second sees the newer kind next to its own", async ({
  page,
  context,
  request,
}) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  await addFamily(request, tree.id);
  const other = await context.newPage();
  const change = async (window: Page, kind: string) => {
    await personPanel(window).getByRole("button", { name: texts["relative.kind"] }).click();
    await window.getByRole("option", { name: kind, exact: true }).click();
  };
  const save = (window: Page) => personPanel(window).getByRole("button", { name: texts["tree.save"] });
  for (const window of [page, other]) {
    await window.goto(`/trees/${tree.id}`);
    await card(window, family.ann).click();
    await row(window, texts["view.parents"], family.bob).getByRole("button", { name: texts["link.change"] }).click();
  }
  await change(page, texts["relatives.adoptive"]);
  await change(other, texts["relatives.foster"]);
  await save(other).click();
  await expect(row(other, texts["view.parents"], family.bob)).toContainText(texts["relatives.foster"]);
  await save(page).click();

  await expect(personPanel(page).getByRole("alert")).toContainText(texts["relatives.foster"]);
  expect(await page.evaluate(lowContrastTexts)).toEqual([]);
  await save(page).click();
  await expect(row(page, texts["view.parents"], family.bob)).toContainText(texts["relatives.adoptive"]);
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, ukrainian, hebrew]) {
    test(`MAP-010, ONT-020, ONT-021, GEN-012: links are changed and deleted by touch in ${language.name}`, async ({
      page,
      request,
    }) => {
      const { texts } = language;
      const tree = await createTree(request, newName("Koval"));
      const ids = await addFamily(request, tree.id);
      const panel = personPanel(page);
      const save = panel.getByRole("button", { name: texts["tree.save"] });
      const kind = panel.getByRole("button", { name: texts["relative.kind"] });
      const question = page.getByRole("alertdialog");
      const chooseKind = async (name: string) => {
        await kind.tap();
        await page.getByRole("option", { name, exact: true }).tap();
      };
      const expectReadable = async () => {
        const widths = await panel.evaluate((part) => [part.scrollWidth, part.clientWidth] as const);
        expect(widths[0]).toBeLessThanOrEqual(widths[1]);
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
        expect(await page.evaluate(lowContrastTexts)).toEqual([]);
      };
      await page.goto(`/trees/${tree.id}`);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }
      await card(page, family.ann).tap();
      const bob = row(page, texts["view.parents"], family.bob);
      const changeBob = bob.getByRole("button", { name: texts["link.change"] });

      await test.step("a birth link becomes an adoptive one", async () => {
        await changeBob.tap();
        await chooseKind(texts["relatives.adoptive"]);
        await expectReadable();
        await save.tap();
        await expect(bob).toContainText(texts["relatives.adoptive"]);
        await expect(changeBob).toBeFocused();
        await expectReadable();
      });

      await test.step("a second birth mother is refused, and the old kind is shown", async () => {
        const link = await request.post(`/api/trees/${tree.id}/people/${ids.get("ann") ?? ""}/parentages`, {
          data: { parentId: ids.get("elizabeth"), kind: "step" },
        });
        expect(link.status()).toBe(201);
        await page.reload();
        const elizabeth = row(page, texts["view.parents"], family.elizabeth);
        await elizabeth.getByRole("button", { name: texts["link.change"] }).tap();
        await chooseKind(texts["relatives.birth"]);
        await save.tap();
        await expect(panel.getByRole("alert")).toHaveText(texts["relative.secondBirthMother"]);
        await expect(kind).toContainText(texts["relatives.step"]);
        await expectReadable();
        await panel.getByRole("button", { name: texts["person.cancel"] }).tap();
      });

      await test.step("a link is deleted, and both people stay", async () => {
        await changeBob.tap();
        await panel.getByRole("button", { name: texts["link.delete"] }).tap();
        await expect(question).toContainText(texts["link.bothStay"]);
        await expectReadable();
        await question.getByRole("button", { name: texts["person.delete"] }).tap();
        await expect(bob).toHaveCount(0);
        await expect(panel.getByRole("button", { name: texts["relative.add"] })).toBeFocused();
      });

      await test.step("a couple becomes a marriage", async () => {
        const antony = row(page, texts["relatives.partners"], family.antony);
        await expect(antony).toContainText(texts["union.notKnown"]);
        await antony.getByRole("button", { name: texts["union.change"] }).tap();
        await expect(panel).toContainText(texts["union.noMarriage"]);
        await panel.getByText(texts["union.marriage"], { exact: true }).tap();
        await expectReadable();
        await save.tap();
        await expect(antony).toContainText(texts["union.marriage"]);
      });

      await test.step("another couple is deleted, and the child keeps both parents", async () => {
        await relativesIn(page, texts["view.parents"]).filter({ hasText: family.alice.english }).tap();
        await expect(personHeading(page)).toContainText(family.alice.english);
        const couple = row(page, texts["relatives.partners"], family.bob);
        await couple.getByRole("button", { name: texts["union.change"] }).tap();
        await panel.getByRole("button", { name: texts["union.delete"] }).tap();
        await expect(question).toContainText(texts["union.bothStay"]);
        await question.getByRole("button", { name: texts["person.delete"] }).tap();
        await expect(couple).toHaveCount(0);
        await relativesIn(page, texts["view.children"]).filter({ hasText: family.chen.english }).tap();
        await expect(personHeading(page)).toContainText(family.chen.english);
        await expect(relativesIn(page, texts["view.parents"])).toHaveCount(2);
      });
    });
  }
});
