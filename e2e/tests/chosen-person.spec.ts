import { expect, type Locator, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { addFamily, family } from "./family";
import { changeLanguage, english, expectWorkingPage, hebrew, type Language, ukrainian } from "./languages";
import { addPerson, personHeading, personPanel, relativesIn, section } from "./people";
import { createTree, newName } from "./trees";

type Person = (typeof family)[keyof typeof family];

const nameOf = ({ ukrainian, english }: Person) => `${ukrainian} ${english}`;
const card = (page: Page, person: Person) => page.locator(".person-card", { hasText: person.english });
const relative = (page: Page, person: Person) => personPanel(page).getByRole("button", { name: nameOf(person) });

async function boxOf(part: Locator) {
  const box = await part.boundingBox();
  if (box === null) {
    throw new Error("The page does not show this part");
  }
  return { ...box, right: box.x + box.width, bottom: box.y + box.height };
}

async function openFamily(page: Page, treeId: string, language: Language) {
  await page.goto(`/trees/${treeId}`);
  if (language !== english) {
    await changeLanguage(page, english, language);
  }
  await expectWorkingPage(page, language, "view.parents");
  await expect(card(page, family.ann)).toBeVisible();
}

for (const language of [english, hebrew]) {
  test(`KIN-027, ONT-027: a press on Ann shows her relatives next to the tree in ${language.name}`, async ({
    page,
    request,
  }) => {
    const { texts } = language;
    const tree = await createTree(request, newName("Koval"));
    await addFamily(request, tree.id);
    await openFamily(page, tree.id, language);
    // The panel opens next to Chen's card, and the card does not move away from the pointer.
    const before = await boxOf(card(page, family.chen));
    await card(page, family.chen).click();
    await expect(personHeading(page)).toHaveText(nameOf(family.chen));
    const after = await boxOf(card(page, family.chen));
    expect(Math.abs(after.x - before.x)).toBeLessThan(2);
    expect(Math.abs(after.y - before.y)).toBeLessThan(2);
    await page.getByRole("button", { name: texts["view.closePanel"], exact: true }).click();
    await expect(personPanel(page)).toHaveCount(0);

    // Ann's card is where the panel opens, so the tree moves.
    await card(page, family.ann).click();

    await expect(personHeading(page)).toHaveText(nameOf(family.ann));
    for (const [heading, people, mark] of [
      [texts["view.parents"], [family.alice, family.bob], ""],
      [texts["relatives.partners"], [family.antony, family.david], ` ${texts["union.notKnown"]}`],
      [texts["relatives.siblings"], [family.chen], ""],
    ] as const) {
      await expect(relativesIn(page, heading)).toHaveText(people.map((person) => nameOf(person) + mark));
    }
    await expect(card(page, family.ann)).toBeInViewport({ ratio: 0.999 });
    await expect(page.locator(".person-card")).toHaveCount(9);
    const panel = await boxOf(personPanel(page));
    const window = await boxOf(page.locator(".tree-window"));
    if (language === hebrew) {
      expect(panel.right).toBeLessThanOrEqual(window.x + 1);
      expect((await boxOf(card(page, family.ann))).x).toBeGreaterThanOrEqual(panel.right);
    } else {
      expect(panel.x).toBeGreaterThanOrEqual(window.right - 1);
      expect((await boxOf(card(page, family.ann))).right).toBeLessThanOrEqual(panel.x);
    }
    expect(await page.evaluate(lowContrastTexts)).toEqual([]);

    await relative(page, family.chen).click();
    await expect(personHeading(page)).toHaveText(nameOf(family.chen));
    await expect(card(page, family.chen)).toBeInViewport({ ratio: 0.999 });
    await page.getByRole("button", { name: texts["view.aroundThis"] }).click();
    await expect(page).toHaveURL(/around=([^&]+)&person=\1$/);
    await expect(card(page, family.chen)).toBeInViewport({ ratio: 0.999 });

    await page.getByRole("button", { name: texts["view.makeFirst"] }).click();
    await expect(page.getByText(texts["view.isFirst"])).toBeVisible();
    await page.goto(`/trees/${tree.id}`);
    await card(page, family.chen).click();
    await expect(page.getByText(texts["view.isFirst"])).toBeVisible();
  });
}

test("KIN-027: Escape closes the panel, and the focus returns to the card", async ({ page, request }) => {
  const tree = await createTree(request, newName("Koval"));
  await addFamily(request, tree.id);
  await openFamily(page, tree.id, english);
  await card(page, family.nicole).focus();
  await page.keyboard.press("Enter");
  await expect(personHeading(page)).toHaveText(nameOf(family.nicole));
  await expect(personPanel(page)).toBeFocused();
  await page.keyboard.press("Escape");

  await expect(personPanel(page)).toHaveCount(0);
  await expect(card(page, family.nicole)).toBeFocused();
  await expect(card(page, family.nicole)).toBeInViewport({ ratio: 0.999 });
});

test("KIN-004, GEN-011: a half-brother is marked, and so is a brother for whom a parent is not known", async ({
  page,
  request,
}) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  const ids: Record<string, string> = {};
  for (const name of ["Mother", "Father", "Stepfather", "Olena", "Half", "Unknown"]) {
    const sex = ["Mother", "Olena"].includes(name) ? "female" : "male";
    ids[name] = (await addPerson(request, tree.id, { ukrainian: name, english: `${name} Koval` }, sex)).id;
  }
  for (const [child, parent] of [
    ["Olena", "Mother"],
    ["Olena", "Father"],
    ["Half", "Mother"],
    ["Half", "Stepfather"],
    ["Unknown", "Mother"],
  ] as const) {
    const answer = await request.post(`/api/trees/${tree.id}/people/${ids[child] ?? ""}/parentages`, {
      data: { parentId: ids[parent], kind: "birth" },
    });
    expect(answer.status()).toBe(201);
  }
  await page.goto(`/trees/${tree.id}/people/${ids.Olena ?? ""}`);

  const siblings = section(page, texts["relatives.siblings"]);
  await expect(siblings.getByRole("button", { name: "Half Koval" })).toContainText("Half-brother");
  await expect(siblings.getByRole("button", { name: "Unknown Koval" })).toContainText(texts["relatives.fullOrHalf"]);
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, ukrainian, hebrew]) {
    test(`MAP-010, KIN-027: the panel covers the lower part, and the card is above it in ${language.name}`, async ({
      page,
      request,
    }) => {
      const { texts } = language;
      const tree = await createTree(request, newName("Koval"));
      await addFamily(request, tree.id);
      await openFamily(page, tree.id, language);
      const expectCardAbovePanel = async (person: Person) => {
        await expect(personHeading(page)).toHaveText(nameOf(person));
        await expect(async () => {
          const chosen = await boxOf(card(page, person));
          const panel = await boxOf(personPanel(page));
          const top = await boxOf(page.getByRole("banner"));
          expect(chosen.y).toBeGreaterThanOrEqual(top.bottom);
          expect(chosen.bottom).toBeLessThanOrEqual(panel.y);
          expect(chosen.x).toBeGreaterThanOrEqual(0);
          expect(chosen.right).toBeLessThanOrEqual(360);
        }).toPass({ timeout: 5000 });
      };
      await card(page, family.ann).tap();
      await expectCardAbovePanel(family.ann);
      const panel = await boxOf(personPanel(page));
      expect(panel.y).toBeGreaterThan(640 * 0.4);
      expect([panel.x, panel.width, Math.round(panel.bottom)]).toEqual([0, 360, 640]);
      const widths = await personPanel(page).evaluate((part) => [part.scrollWidth, part.clientWidth] as const);
      expect(widths[0]).toBeLessThanOrEqual(widths[1]);
      expect(await page.evaluate(lowContrastTexts)).toEqual([]);

      // These cards were under the panel or outside the screen.
      for (const person of [family.chen, family.nicole, family.elizabeth]) {
        await relative(page, person).tap();
        await expectCardAbovePanel(person);
      }

      await page.getByRole("button", { name: texts["view.closePanel"], exact: true }).tap();
      await expect(personPanel(page)).toHaveCount(0);
      await expect(card(page, family.elizabeth)).toBeInViewport({ ratio: 0.999 });
    });
  }
});
