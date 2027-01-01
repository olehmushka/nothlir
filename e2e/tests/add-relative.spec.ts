import { type APIRequestContext, expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { family } from "./family";
import { changeLanguage, english, expectWorkingPage, hebrew, type Language, ukrainian } from "./languages";
import { addPerson, addPersonWithParts, personHeading, personPanel, relativesIn } from "./people";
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

/** Types a given name and a surname in both languages. The list of people is filtered by these two (GEN-051). */
async function typeName(page: Page, { ukrainian, english: inEnglish }: Person) {
  const { texts } = english;
  for (const [index, name] of [ukrainian, inEnglish].entries()) {
    const [givenName = "", surname = ""] = name.split(" ");
    await page.getByRole("textbox", { name: texts["name.givenName"], exact: true }).nth(index).fill(givenName);
    await page.getByRole("textbox", { name: texts["name.surnameAtBirth"], exact: true }).nth(index).fill(surname);
  }
}

/** Finds someone who is in the tree by the start of a name, and chooses them in the form. */
async function chooseInTree(page: Page, language: Language, nameStart: string, person: Person) {
  const { texts } = language;
  await choice(page, texts["relative.inTree"]).click();
  await personPanel(page).getByRole("searchbox", { name: texts["people.find"] }).fill(nameStart);
  const rows = personPanel(page).getByRole("option");
  await expect(rows).toHaveText([nameOf(person)]);
  await rows.click();
  await expect(button(page, language, "relative.chooseOther")).toBeFocused();
}

test("KIN-028, GEN-010, GEN-051, GEN-024, ONT-027: the whole family is entered through the tree only", async ({
  page,
  request,
}) => {
  // The test waits for the tree to stop before each of the nine steps.
  test.setTimeout(60_000);
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  await page.goto(`/trees/${tree.id}`);
  await page.getByRole("link", { name: texts["people.addFirst"] }).click();
  await typeName(page, family.ann);
  await page.getByRole("button", { name: texts["person.add"] }).click();
  await card(page, family.ann).click();
  await expect(personHeading(page)).toHaveText(nameOf(family.ann));
  const ann = { id: chosenId(page) };

  /** Chooses a person, adds a relative, and checks that the card of the first one does not move. */
  const add = async (from: Person, open: Text, word: Text | null, relative: Person, nameStart?: string) => {
    await test.step(`add ${relative.english} from ${from.english}`, async () => {
      // The card can be under the panel or outside the window after the person before was added.
      await button(page, english, "view.everyone").click();
      await page.waitForTimeout(400);
      await card(page, from).click();
      await expect(personHeading(page)).toHaveText(nameOf(from));
      await button(page, english, open).click();
      if (word !== null) await choice(page, texts[word]).first().click();
      if (nameStart === undefined) await typeName(page, relative);
      else await chooseInTree(page, english, nameStart, relative);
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
  // Both are in the tree already.
  await add(family.ann, "relative.addPartner", null, family.antony, "ant");
  await add(family.ann, "relative.addPartner", null, family.david);

  await page.goto(`/trees/${tree.id}?person=${ann.id}`);
  await expect(page.locator(".person-card")).toHaveCount(9);
  await expect(relativesIn(page, texts["relatives.partners"])).toHaveText(
    [family.antony, family.david].map((person) => `${nameOf(person)} ${texts["union.notKnown"]}`),
  );
  const view = await viewAround(request, tree.id, ann.id);
  expect([view.people.length, view.unions.length, view.parentages.length]).toEqual([9, 5, 8]);

  await button(page, english, "relative.addChild").click();
  await expect(personPanel(page).getByRole("radio", { name: nameOf(family.david) })).toBeChecked();
  expect(await page.evaluate(lowContrastTexts)).toEqual([]);
});

test("ONT-021, ONT-022, ONT-023: a refused link between two people of the tree has a reason and a way on", async ({
  page,
  request,
}) => {
  const { texts } = english;
  const tree = await createTree(request, newName("Koval"));
  const ids = new Map<Person, string>();
  for (const [person, sex] of [
    [family.ann, "female"],
    [family.alice, "female"],
    [family.bob, "male"],
    [family.kevin, "male"],
  ] as const) {
    const parts = (name: string) => name.split(" ") as [givenName: string, surname: string];
    const forms = { ukrainian: parts(person.ukrainian), english: parts(person.english) };
    ids.set(person, (await addPersonWithParts(request, tree.id, forms, sex)).id);
  }
  // The two birth parents also become a couple (GEN-012).
  for (const parent of [family.alice, family.bob]) {
    const link = await request.post(`/api/trees/${tree.id}/people/${ids.get(family.ann) ?? ""}/parentages`, {
      data: { parentId: ids.get(parent), kind: "birth" },
    });
    expect(link.status()).toBe(201);
  }
  const open = async (person: Person, text: Text) => {
    await page.goto(`/trees/${tree.id}?person=${ids.get(person) ?? ""}`);
    await button(page, english, text).click();
  };
  const reason = personPanel(page).getByRole("alert");
  const save = button(page, english, "tree.save");

  await test.step("Ann can't be a parent of her father", async () => {
    await open(family.bob, "relative.addParent");
    await chooseInTree(page, english, "ann", family.ann);
    await save.click();
    await expect(reason).toHaveText(texts["relative.ownAncestor"]);
  });

  await test.step("the couple that exists is shown", async () => {
    await open(family.bob, "relative.addPartner");
    await chooseInTree(page, english, "ali", family.alice);
    await save.click();
    await expect(reason).toHaveText(texts["relative.alreadyCouple"]);
    expect(await page.evaluate(lowContrastTexts)).toEqual([]);
    await personPanel(page).getByRole("button", { name: /^Show .*Bob Koval.*Alice Koval/ }).click();
    await expect(personHeading(page)).toHaveText(nameOf(family.alice));
    await expect(card(page, family.alice)).toHaveAttribute("aria-current", "true");
    await expect(card(page, family.bob)).toBeVisible();
  });

  await test.step("a third birth parent can become an adoptive one", async () => {
    await open(family.ann, "relative.addParent");
    await chooseInTree(page, english, "kev", family.kevin);
    await save.click();
    await expect(reason).toHaveText(texts["relative.thirdBirthParent"]);
    await expect(reason).toBeInViewport();
    const kind = personPanel(page).getByRole("button", { name: texts["relative.kind"] });
    await expect(kind).toBeFocused();
    await kind.click();
    await page.getByRole("option", { name: texts["relatives.adoptive"] }).click();
    await save.click();
    await expect(personHeading(page)).toHaveText(nameOf(family.kevin));
  });

  const view = await viewAround(request, tree.id, ids.get(family.ann) ?? "");
  expect([view.people.length, view.unions.length, view.parentages.length]).toEqual([4, 1, 3]);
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

    test(`MAP-010, MAP-012, GEN-051: someone in the tree is found and linked by touch in ${language.name}`, async ({
      page,
      request,
    }) => {
      const { texts } = language;
      const tree = await createTree(request, newName("Koval"));
      const ann = await addPersonWithParts(request, tree.id, { ukrainian: ["Ганна", "Коваль"], english: ["Ann", "Koval"] });
      // With so many people, the list is longer than its box.
      for (let number = 10; number < 30; number++) {
        await addPersonWithParts(request, tree.id, { ukrainian: ["Тарас", `Бойко${String(number)}`] });
      }
      await addPersonWithParts(request, tree.id, { ukrainian: ["Антон", "Шевчук"], english: ["Antony", "Shevchuk"] });
      await page.goto(`/trees/${tree.id}?person=${ann.id}`);
      if (language !== english) {
        await changeLanguage(page, english, language);
      }
      await button(page, language, "relative.addPartner").tap();
      await choice(page, texts["relative.inTree"]).tap();
      const list = personPanel(page).getByRole("listbox");
      await expect(list.getByRole("option").first()).toBeVisible();
      // The list moves inside its own box, so the button that saves stays near.
      const sizes = await list.evaluate((box) => [box.clientHeight, box.scrollHeight] as const);
      expect(sizes[0]).toBeLessThanOrEqual(240);
      expect(sizes[1]).toBeGreaterThan(sizes[0]);
      const widths = await personPanel(page).evaluate((part) => [part.scrollWidth, part.clientWidth] as const);
      expect(widths[0]).toBeLessThanOrEqual(widths[1]);

      await personPanel(page).getByRole("searchbox").fill("SHEV");
      await expect(list.getByRole("option")).toHaveText([nameOf(family.antony)]);
      expect(await page.evaluate(lowContrastTexts)).toEqual([]);
      await list.getByRole("option").tap();
      await button(page, language, "tree.save").tap();
      await expect(personHeading(page)).toHaveText(nameOf(family.antony));
    });
  }
});
