import { expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { addFamily, family } from "./family";
import { changeLanguage, english, expectWorkingPage, hebrew } from "./languages";
import { addPerson } from "./people";
import { createTree, newName } from "./trees";

type Person = (typeof family)[keyof typeof family];

const cards = (page: Page) => page.getByRole("main").getByRole("button");
const card = (page: Page, { ukrainian, english }: Person) =>
  page.getByRole("main").getByRole("button", { name: `${ukrainian} ${english}` });

async function boxOf(page: Page, person: Person) {
  const box = await card(page, person).boundingBox();
  if (box === null) {
    throw new Error(`The page does not show ${person.english}`);
  }
  return box;
}

test("KIN-020, KIN-022, KIN-024, ONT-027: the nine people are drawn once, with both partners next to Ann", async ({
  page,
  request,
}) => {
  const tree = await createTree(request, newName("Koval"));
  await addFamily(request, tree.id);
  await page.goto(`/trees/${tree.id}`);
  await expectWorkingPage(page, english, "view.sameGeneration");

  await expect(cards(page)).toHaveCount(9);
  for (const person of Object.values(family)) {
    await expect(card(page, person)).toHaveCount(1);
    await expect(card(page, person).getByText(person.ukrainian, { exact: true })).toBeVisible();
    await expect(card(page, person).getByText(person.english, { exact: true })).toBeVisible();
  }

  const ann = await boxOf(page, family.ann);
  const partners = [await boxOf(page, family.antony), await boxOf(page, family.david)].sort((a, b) => a.x - b.x);
  const [before, after] = partners;
  if (before === undefined || after === undefined) {
    throw new Error("Ann needs two partners");
  }
  expect(partners.map(({ y }) => y)).toEqual([ann.y, ann.y]);
  const between: string[] = [];
  for (const person of Object.values(family)) {
    const { x, y } = await boxOf(page, person);
    if (y === ann.y && x > before.x && x < after.x) {
      between.push(person.english);
    }
  }
  expect(between).toEqual([family.ann.english]);
  expect((await boxOf(page, family.alice)).y).toBeLessThan(ann.y);
});

test("KIN-025, MAP-012: in Hebrew the picture goes from right to left, and an English name does not", async ({
  page,
  request,
}) => {
  const tree = await createTree(request, newName("Koval"));
  await addFamily(request, tree.id);
  await page.goto(`/trees/${tree.id}`);
  const order = async () => {
    const places: [string, number][] = [];
    for (const person of Object.values(family)) {
      const { x, y } = await boxOf(page, person);
      places.push([person.english, y * 10_000 + x]);
    }
    return places.sort(([, a], [, b]) => a - b).map(([name]) => name);
  };
  await expectWorkingPage(page, english, "view.parents");
  const before = await order();
  await changeLanguage(page, english, hebrew);
  await expectWorkingPage(page, hebrew, "view.parents");

  // There are four people in the first row and five in the second one.
  expect(await order()).toEqual([...before.slice(0, 4).reverse(), ...before.slice(4).reverse()]);
  const letters = await card(page, family.ann)
    .getByText(family.ann.english, { exact: true })
    .evaluate((name) => {
      const text = name.firstChild;
      if (text === null) {
        throw new Error("The name is empty");
      }
      return [...(text.textContent ?? "")].map((_, index) => {
        const letter = document.createRange();
        letter.setStart(text, index);
        letter.setEnd(text, index + 1);
        return letter.getBoundingClientRect().left;
      });
    });
  expect(letters).toEqual(letters.toSorted((a, b) => a - b));
  // But the name begins at the side where the page begins, next to the sign of the person.
  const ann = await boxOf(page, family.ann);
  expect(Math.min(...letters)).toBeGreaterThan(ann.x + 20);
});

test("a very long name does not make the card larger, and a screen reader gets all of it", async ({
  page,
  request,
}) => {
  const long = { ukrainian: "Вольфешлегельштайн ".repeat(8).trim(), english: "Wolfeschlegelsteinhausen".repeat(6) };
  const shortTree = await createTree(request, newName("Koval"));
  await addPerson(request, shortTree.id, family.ann);
  const longTree = await createTree(request, newName("Koval"));
  await addPerson(request, longTree.id, long);
  await page.goto(`/trees/${shortTree.id}`);
  const { width, height } = await boxOf(page, family.ann);
  await page.goto(`/trees/${longTree.id}`);

  // The name of the button is what a screen reader says.
  const box = await boxOf(page, long);
  expect([box.width, box.height]).toEqual([width, height]);
  const outside = await card(page, long).evaluate((button) => {
    const edge = button.getBoundingClientRect();
    return [...button.querySelectorAll("bdi")].filter((name) => {
      const { left, right, top, bottom } = name.getBoundingClientRect();
      return left < edge.left || right > edge.right || top < edge.top || bottom > edge.bottom;
    }).length;
  });
  expect(outside).toBe(0);
});

for (const colorScheme of ["light", "dark"] as const) {
  test(`MAP-013: cards, lines and labels are easy to see on a ${colorScheme} page`, async ({ page, request }) => {
    const tree = await createTree(request, newName("Koval"));
    await addFamily(request, tree.id);
    await page.emulateMedia({ colorScheme });
    await page.goto(`/trees/${tree.id}`);
    await expectWorkingPage(page, english, "view.parents");

    expect(await page.evaluate(lowContrastTexts)).toEqual([]);
    // The test of the theme measures the colours of the lines. Here, each couple must really have one.
    const lines = await page.locator(".tree-line").evaluateAll((all) =>
      all.map((line) => {
        const { stroke, strokeWidth } = getComputedStyle(line);
        return { stroke, width: parseFloat(strokeWidth) };
      }),
    );
    expect(new Set(lines.map(({ stroke }) => stroke)).size).toBe(5);
    expect(lines.every(({ stroke, width }) => stroke.startsWith("rgb(") && width >= 2)).toBe(true);
  });
}

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, hebrew]) {
    test(`KIN-025: every card can be reached by scrolling in ${language.name}`, async ({ page, request }) => {
      const tree = await createTree(request, newName("Koval"));
      await addFamily(request, tree.id);
      await page.goto(`/trees/${tree.id}`);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }
      await expectWorkingPage(page, language, "view.parents");

      for (const person of Object.values(family)) {
        await card(page, person).scrollIntoViewIfNeeded();
        await expect(card(page, person)).toBeInViewport({ ratio: 0.99 });
        // The label of the row stays in the window.
        await expect(page.getByText(language.texts["view.parents"], { exact: true })).toBeInViewport();
      }
    });
  }
});
