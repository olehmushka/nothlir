import { type Browser, expect, type Page, test } from "@playwright/test";

import { recordsOf, restartServer } from "./compose";
import { family } from "./family";
import { changeLanguage, english, expectWorkingPage, hebrew, type Language } from "./languages";
import { personHeading, personPanel, relativesIn } from "./people";
import { button, card, choice, chooseInTree, nameOf, type Person, type Text, typeName, viewAround } from "./relatives";
import { newName } from "./trees";

const { texts } = english;
const cards = (page: Page) => page.locator(".person-card");

// This is the main path of E003. playwright.config.ts runs it alone, because it restarts the server.
test("ONT-020, ONT-022, ONT-027, GEN-017, GEN-026, KIN-020, KIN-025, MAP-006, MAP-010: a family is linked from start to end", async ({
  page,
  request,
  browser,
}) => {
  // The test waits for the tree to stop before many steps, and for the server to stop and start.
  test.setTimeout(180_000);
  const start = Date.now();
  const save = button(page, english, "tree.save");

  await test.step("create an empty tree, and add Ann as its first person", async () => {
    await page.goto("/");
    await page.getByRole("link", { name: /^Create/ }).click();
    const treeName = newName("Koval");
    await page.getByRole("textbox", { name: texts["tree.name"] }).fill(treeName);
    await page.getByRole("button", { name: texts["trees.create"] }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(treeName);
    await page.getByRole("link", { name: texts["people.addFirst"] }).click();
    await typeName(page, family.ann);
    await page.getByText(texts["sex.female"], { exact: true }).click();
    await page.getByRole("button", { name: texts["person.add"] }).click();
    await expect(cards(page)).toHaveCount(1);
  });
  const tree = new URL(page.url()).pathname.split("/").at(-1) ?? "";

  /** Chooses a person in the tree. */
  const choose = async (person: Person) => {
    // The card can be under the panel or outside the window after the step before.
    await button(page, english, "view.everyone").click();
    // The tree glides to its new place.
    await page.waitForTimeout(400);
    await card(page, person).click();
    await expect(personHeading(page)).toHaveText(nameOf(person));
  };
  /** Adds a new relative in one step from a person in the tree. */
  const add = async (from: Person, open: Text, word: Text | null, relative: Person) => {
    await test.step(`add ${relative.english} from ${from.english}`, async () => {
      await choose(from);
      await button(page, english, open).click();
      if (word !== null) await choice(page, texts[word]).first().click();
      await typeName(page, relative);
      await save.click();
      await expect(personHeading(page)).toHaveText(nameOf(relative));
    });
  };

  await add(family.ann, "relative.addParent", "relative.father", family.bob);
  await add(family.ann, "relative.addParent", "relative.mother", family.alice);
  await add(family.ann, "relative.add", "relative.brother", family.chen);
  await add(family.chen, "relative.addPartner", null, family.nicole);
  await add(family.nicole, "relative.addParent", "relative.father", family.kevin);
  await add(family.nicole, "relative.addParent", "relative.mother", family.elizabeth);
  // Elizabeth is suggested as the other parent (GEN-024).
  await add(family.kevin, "relative.addChild", "relative.son", family.antony);
  await test.step("make a couple of Ann and Antony, who are both in the tree", async () => {
    await choose(family.ann);
    await button(page, english, "relative.addPartner").click();
    await chooseInTree(page, english, "ant", family.antony);
    await save.click();
    await expect(personHeading(page)).toHaveText(nameOf(family.antony));
  });
  await add(family.ann, "relative.addPartner", null, family.david);

  await choose(family.ann);
  const ann = new URL(page.url()).searchParams.get("person") ?? "";
  const annInTree = `/trees/${tree}?person=${ann}`;
  /** Opens the tree around Ann, and checks that the whole family is there, each person once. */
  const expectWholeFamily = async () => {
    await page.goto(annInTree);
    await expect(cards(page)).toHaveCount(9);
    for (const person of Object.values(family)) {
      await expect(card(page, person)).toHaveCount(1);
    }
    await expect(relativesIn(page, texts["relatives.partners"])).toHaveText(
      [family.antony, family.david].map((person) => `${nameOf(person)} ${texts["union.notKnown"]}`),
    );
  };
  await test.step("see nine people, five unions and eight parentages", async () => {
    await expectWholeFamily();
    const { unions, parentages } = await viewAround(request, tree, ann);
    expect([unions.length, parentages.length]).toEqual([5, 8]);
  });

  for (const [parent, nameStart] of [
    [family.kevin, "kev"],
    [family.elizabeth, "eli"],
  ] as const) {
    await test.step(`add ${parent.english} as an adoptive parent of Chen, who has birth parents`, async () => {
      await choose(family.chen);
      await button(page, english, "relative.addParent").click();
      await chooseInTree(page, english, nameStart, parent);
      await personPanel(page).getByRole("button", { name: texts["relative.kind"] }).click();
      await page.getByRole("option", { name: texts["relatives.adoptive"] }).click();
      await save.click();
      await expect(personHeading(page)).toHaveText(nameOf(parent));
    });
  }
  await test.step("see all four parents of Chen", async () => {
    await choose(family.chen);
    const parents = relativesIn(page, texts["view.parents"]);
    await expect(parents).toHaveCount(4);
    for (const [parent, kind] of [
      [family.alice, null],
      [family.bob, null],
      [family.kevin, texts["relatives.adoptive"]],
      [family.elizabeth, texts["relatives.adoptive"]],
    ] as const) {
      const row = personPanel(page).getByRole("listitem").filter({ hasText: parent.english });
      await expect(row).toHaveCount(1);
      if (kind === null) await expect(row).not.toContainText(texts["relatives.adoptive"]);
      else await expect(row).toContainText(kind);
    }
  });

  await test.step("Ann can't be a parent of her father, and the reason is shown", async () => {
    await choose(family.bob);
    await button(page, english, "relative.addParent").click();
    await chooseInTree(page, english, "ann", family.ann);
    await save.click();
    await expect(personPanel(page).getByRole("alert")).toHaveText(texts["relative.ownAncestor"]);
  });

  await expectWholeFamily();
  const before = await viewAround(request, tree, ann);
  expect([before.people.length, before.unions.length, before.parentages.length]).toEqual([9, 5, 10]);

  await test.step("delete Antony, after the question showed his three links", async () => {
    await choose(family.antony);
    await button(page, english, "deletion.ask").click();
    const question = page.getByRole("alertdialog");
    const links = question.getByRole("listitem");
    await expect(links).toHaveCount(3);
    for (const { english: name } of [family.ann, family.kevin, family.elizabeth]) {
      await expect(links.filter({ hasText: name })).toHaveCount(1);
    }
    await question.getByRole("button", { name: texts["person.delete"], exact: true }).click();
    await expect(card(page, family.antony)).toHaveCount(0);
    await expect(cards(page)).toHaveCount(8);
  });

  await test.step("restore him, and see nine people with the same links", async () => {
    // The message with this button goes away by itself, so the page is not loaded again before it.
    await page.locator(".tree-notice").getByRole("button", { name: texts["restoration.restore"] }).click();
    await expect(personHeading(page)).toHaveText(nameOf(family.antony));
    await expectWholeFamily();
    expect(await viewAround(request, tree, ann)).toEqual(before);
  });

  await test.step("restart the server, and see everything again", async () => {
    restartServer();
    await expectWholeFamily();
    expect(await viewAround(request, tree, ann)).toEqual(before);
  });

  await test.step("on a phone in Hebrew, see the family and add a child of Ann and Antony by touch", async () => {
    await addChildOnPhone(browser, annInTree);
    const after = await viewAround(request, tree, ann);
    expect([after.people.length, after.unions.length, after.parentages.length]).toEqual([10, 5, 12]);
  });

  await test.step("read the record of each change", () => {
    const records = recordsOf(tree);
    const added = (...commands: string[]) => commands.map((command) => ({ command, before: null }));
    // The exact list also shows that the refused link of Ann and Bob left nothing behind.
    expect(records.map(({ command, before }) => ({ command, before }))).toEqual([
      ...added("create_tree", "add_person"),
      // Bob, and Alice. The second birth parent also makes the couple (GEN-012).
      ...added("add_person", "add_parentage"),
      ...added("add_person", "add_parentage", "add_union"),
      // Chen gets both parents of Ann (GEN-011).
      ...added("add_person", "add_parentage", "add_parentage"),
      // Nicole, Kevin and Elizabeth.
      ...added("add_person", "add_union"),
      ...added("add_person", "add_parentage"),
      ...added("add_person", "add_parentage", "add_union"),
      // Antony, his union with Ann, and David.
      ...added("add_person", "add_parentage", "add_parentage"),
      ...added("add_union"),
      ...added("add_person", "add_union"),
      // The two adoptive parents of Chen.
      ...added("add_parentage", "add_parentage"),
      {
        command: "delete_person",
        before: expect.objectContaining({
          parentages: [expect.any(String), expect.any(String)],
          unions: [expect.any(String)],
        }),
      },
      { command: "restore_person", before: { deletedAt: expect.any(String) } },
      // The child of Ann and Antony.
      ...added("add_person", "add_parentage", "add_parentage"),
    ]);
    // There is no sign-in yet, so one user makes all changes.
    expect(new Set(records.map(({ user }) => user)).size).toBe(1);
    for (const { time } of records) {
      expect(Date.parse(time)).toBeGreaterThanOrEqual(start);
      expect(Date.parse(time)).toBeLessThanOrEqual(Date.now());
    }
  });
});

/** Opens the family on a phone, and adds a child without a name, because ONT-027 gives this child no name. */
async function addChildOnPhone(browser: Browser, address: string) {
  const context = await browser.newContext({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });
  const phone = await context.newPage();
  const inHebrew = hebrew.texts;
  const expectFits = async () => {
    expect(await phone.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  };
  /** The people in the row of Ann, from the left side of the screen to the right one. */
  const order = async () => {
    const places: [string, number][] = [];
    for (const person of [family.ann, family.antony, family.david, family.chen, family.nicole]) {
      const box = await card(phone, person).boundingBox();
      places.push([person.english, box?.x ?? NaN]);
    }
    return places.sort(([, a], [, b]) => a - b).map(([name]) => name);
  };

  // Only the cards near the window are drawn, and the window of a phone is small.
  const showEveryone = async (language: Language) => {
    await button(phone, language, "view.everyone").tap();
    // The tree glides to its new place.
    await phone.waitForTimeout(400);
  };

  await phone.goto(address);
  await showEveryone(english);
  await expect(cards(phone)).toHaveCount(9);
  const fromLeft = await order();
  await changeLanguage(phone, english, hebrew);
  await expectWorkingPage(phone, hebrew, "view.parents");
  await showEveryone(hebrew);
  await expect(cards(phone)).toHaveCount(9);
  expect(await order()).toEqual(fromLeft.toReversed());
  await expectFits();

  await button(phone, hebrew, "relative.addChild").tap();
  await choice(phone, inHebrew["relative.daughter"]).tap();
  // David is suggested, because he was added last.
  await expect(personPanel(phone).getByRole("radio", { name: nameOf(family.david) })).toBeChecked();
  await choice(phone, family.antony.ukrainian).tap();
  await expect(personPanel(phone).getByRole("radio", { name: nameOf(family.antony) })).toBeChecked();
  await expectFits();
  await button(phone, hebrew, "tree.save").tap();

  await expect(personHeading(phone)).toHaveText(inHebrew["name.unknown"]);
  await expect(relativesIn(phone, inHebrew["view.parents"])).toHaveCount(2);
  for (const parent of [family.ann, family.antony]) {
    await expect(relativesIn(phone, inHebrew["view.parents"]).filter({ hasText: parent.english })).toHaveCount(1);
  }
  await showEveryone(hebrew);
  await expect(cards(phone)).toHaveCount(10);
  await expectFits();
  await context.close();
}
