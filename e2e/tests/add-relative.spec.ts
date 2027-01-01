import { type APIRequestContext, expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { family } from "./family";
import { changeLanguage, english, expectWorkingPage, hebrew, type Language, ukrainian } from "./languages";
import { addPerson, personHeading, personPanel, section } from "./people";
import { createTree, newName } from "./trees";

type Person = (typeof family)[keyof typeof family];
type Text = keyof typeof english.texts;

const nameOf = ({ ukrainian, english }: Person) => `${ukrainian} ${english}`;
const card = (page: Page, person: Person) => page.locator(".person-card", { hasText: person.english });
/** The full name in one of the two languages of the tree. The form has them in this order. */
const fullName = (page: Page, { texts }: Language, language: "uk" | "en") =>
  personPanel(page)
    .getByRole("textbox", { name: texts["name.fullName"], exact: true })
    .nth(language === "uk" ? 0 : 1);
const button = (page: Page, { texts }: Language, text: Text) =>
  page.getByRole("button", { name: texts[text], exact: true });
/** A choice in the form. Its circle is hidden from the pointer, so a user presses the text. */
const choice = (page: Page, name: string) => personPanel(page).getByText(name, { exact: true });

async function placeOf(page: Page, person: Person) {
  const box = await card(page, person).boundingBox();
  if (box === null) {
    throw new Error(`The tree does not show ${person.english}`);
  }
  return box;
}

/** The ID of the chosen person is in the address. */
const chosenId = (page: Page) => new URL(page.url()).searchParams.get("person") ?? "";

async function viewAround(request: APIRequestContext, tree: string, person: string) {
  const answer = await request.get(`/api/trees/${tree}/people/${person}/tree-view`);
  expect(answer.status()).toBe(200);
  return (await answer.json()) as { people: object[]; parentages: object[]; unions: object[] };
}

test("KIN-028, GEN-010, GEN-024, ONT-027: the family is entered without leaving the tree", async ({ page, request }) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  const ann = await addPerson(request, tree.id, family.ann);
  await page.goto(`/trees/${tree.id}`);

  /** Chooses a person, adds a relative, and checks that the card of the first one does not move. */
  const add = async (from: Person, open: Text, word: Text | null, relative: Person) => {
    await test.step(`add ${relative.english} from ${from.english}`, async () => {
      // The card can be under the panel or outside the window after the person before was added.
      await button(page, english, "view.everyone").click();
      await page.waitForTimeout(400);
      await card(page, from).click();
      await expect(personHeading(page)).toHaveText(nameOf(from));
      await button(page, english, open).click();
      if (word !== null) await choice(page, texts[word]).first().click();
      await fullName(page, english, "uk").fill(relative.ukrainian);
      await fullName(page, english, "en").fill(relative.english);
      // The tree can still glide after the press on the card.
      await page.waitForTimeout(400);
      const before = await placeOf(page, from);
      await button(page, english, "tree.save").click();

      await expect(personHeading(page)).toHaveText(nameOf(relative));
      await expect(card(page, relative)).toHaveAttribute("aria-current", "true");
      const after = await placeOf(page, from);
      expect(Math.abs(after.x - before.x)).toBeLessThan(1);
      expect(Math.abs(after.y - before.y)).toBeLessThan(1);
      expect(after.width).toBeCloseTo(before.width, 1);
    });
  };

  await add(family.ann, "relative.addParent", "relative.father", family.bob);
  await add(family.ann, "relative.addParent", "relative.mother", family.alice);
  await add(family.ann, "relative.add", "relative.brother", family.chen);
  await add(family.chen, "relative.addPartner", null, family.nicole);
  // They are four links from Ann, so the tree goes on around Nicole.
  await add(family.nicole, "relative.addParent", "relative.father", family.kevin);
  await add(family.nicole, "relative.addParent", "relative.mother", family.elizabeth);
  await add(family.nicole, "relative.add", "relative.brother", family.antony);
  // Both are in the tree already. The form can't link them before T0050.
  const answer = await request.post(`/api/trees/${tree.id}/people/${ann.id}/unions`, {
    data: { partnerId: chosenId(page) },
  });
  expect(answer.status()).toBe(201);
  await add(family.ann, "relative.addPartner", null, family.david);

  await page.goto(`/trees/${tree.id}?person=${ann.id}`);
  await expect(page.locator(".person-card")).toHaveCount(9);
  await expect(section(page, texts["relatives.partners"]).getByRole("button")).toHaveText(
    [family.antony, family.david].map(nameOf),
  );
  const view = await viewAround(request, tree.id, ann.id);
  expect([view.people.length, view.unions.length, view.parentages.length]).toEqual([9, 5, 8]);

  await button(page, english, "relative.addChild").click();
  await expect(personPanel(page).getByRole("radio", { name: nameOf(family.david) })).toBeChecked();
  expect(await page.evaluate(lowContrastTexts)).toEqual([]);
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const language of [english, ukrainian, hebrew]) {
    test(`MAP-010, MAP-011, ONT-021: a parent is added by touch, also after the server refused, in ${language.name}`, async ({
      page,
      request,
    }) => {
      const { texts } = language;
      const tree = await createTree(request, newName("Koval"));
      const ann = await addPerson(request, tree.id, family.ann);
      const bob = await addPerson(request, tree.id, family.bob, "male");
      const link = await request.post(`/api/trees/${tree.id}/people/${ann.id}/parentages`, {
        data: { parentId: bob.id, kind: "birth" },
      });
      expect(link.status()).toBe(201);
      await page.goto(`/trees/${tree.id}`);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }
      await expectWorkingPage(page, language, "view.parents");
      await card(page, family.ann).tap();
      await expect(personHeading(page)).toHaveText(nameOf(family.ann));
      // All three buttons are in the part of the tree above the panel. "tap" checks that nothing covers them.
      for (const text of ["relative.addChild", "relative.addPartner", "relative.addParent"] as const) {
        await expect(button(page, language, text)).toBeInViewport({ ratio: 0.999 });
        await button(page, language, text).tap();
        await expect(personPanel(page).getByRole("heading", { level: 3 })).toHaveText(texts[text]);
      }

      await choice(page, texts["relative.father"]).tap();
      await fullName(page, language, "en").fill(family.alice.english);
      const widths = await personPanel(page).evaluate((part) => [part.scrollWidth, part.clientWidth] as const);
      expect(widths[0]).toBeLessThanOrEqual(widths[1]);
      await button(page, language, "tree.save").tap();
      await expect(personPanel(page).getByRole("alert")).toHaveText(texts["relative.secondBirthFather"]);
      await expect(fullName(page, language, "en")).toHaveValue(family.alice.english);
      expect(await page.evaluate(lowContrastTexts)).toEqual([]);

      await choice(page, texts["relative.mother"]).tap();
      await button(page, language, "tree.save").dblclick();
      await expect(personHeading(page)).toHaveText(family.alice.english);
      const view = await viewAround(request, tree.id, ann.id);
      expect([view.people.length, view.unions.length, view.parentages.length]).toEqual([3, 1, 2]);
    });
  }
});
