import { type APIRequestContext, expect, type Locator, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { changeLanguage, english, expectWorkingPage, hebrew, languageButton, ukrainian } from "./languages";
import { addPerson } from "./people";
import { createTree } from "./trees";

// Add every new page here, with a text that only it shows, so that MAP-010 and MAP-013 are checked for it too.
// ":tree" and ":person" stand for a tree and a person that the test creates, with names that are one very long word.
const pages = [
  { path: "/", text: "trees.heading" },
  { path: "/trees/new", text: "tree.mainLanguage" },
  { path: "/trees/:tree", text: "tree.family" },
  { path: "/trees/:tree?around=0199a000-0000-7000-8000-00000000000f", text: "view.notInTree" },
  { path: "/trees/:tree/settings", text: "tree.mainLanguage" },
  { path: "/trees/:tree/people", text: "people.find" },
  { path: "/trees/:tree/people/new", text: "name.surnameAtBirth" },
  { path: "/trees/:tree/people/:person", text: "sex.heading" },
  { path: "/no/such/page", text: "notFound.heading" },
] as const;

const longName = "Wolfeschlegelsteinhausenbergerdorff".repeat(2);

const ownServer = "http://127.0.0.1:8080";

test("no page sends a request to another server, and the fonts come from ours", async ({ page, request }) => {
  const addresses: string[] = [];
  page.on("request", (sent) => addresses.push(sent.url()));
  for (const { path, text } of pages) {
    await page.goto(await createPage(request, path));
    await expectWorkingPage(page, english, text);
  }
  await changeLanguage(page, english, hebrew);
  await expectWorkingPage(page, hebrew, "notFound.heading");
  const loaded = () =>
    page.evaluate(async () => {
      await document.fonts.ready;
      return [...document.fonts].filter(({ status }) => status === "loaded").map(({ family }) => family.replaceAll('"', ""));
    });

  await expect.poll(loaded).toContain("IBM Plex Sans");
  await expect.poll(loaded).toContain("IBM Plex Sans Hebrew");
  expect(addresses.some((address) => address.endsWith(".woff2"))).toBe(true);
  // A "data:" address is a part of the page itself.
  const others = addresses.filter((address) => !address.startsWith("data:") && new URL(address).origin !== ownServer);
  expect(others).toEqual([]);
});

test("the page shows that the server and the database work", async ({ page }) => {
  await page.goto("/");

  await expect(page.getByRole("heading", { name: "Nothlir" })).toBeVisible();
  await expectWorkingPage(page, english);
});

test("MAP-011: the browser remembers each language that the user chooses", async ({ page, context }) => {
  await page.goto("/");

  // English is last. The browser of this test is in English, so only a saved choice can replace Hebrew.
  let current = english;
  let open = page;
  for (const next of [ukrainian, hebrew, english]) {
    await changeLanguage(open, current, next);
    await expectWorkingPage(open, next);

    await open.close();
    open = await context.newPage();
    await open.goto("/");
    await expectWorkingPage(open, next);
    current = next;
  }
});

test("MAP-012: in Hebrew, the heading is on the right side of the screen", async ({ page }) => {
  await page.goto("/");
  const heading = page.getByRole("heading", { name: "Nothlir" });
  const middle = await page.evaluate(() => window.innerWidth / 2);

  expect((await textEdges(heading)).right).toBeLessThan(middle);

  await changeLanguage(page, english, hebrew);
  await expectWorkingPage(page, hebrew);

  expect((await textEdges(heading)).left).toBeGreaterThan(middle);
});

test("MAP-012: in Hebrew, the frame goes from right to left", async ({ page }) => {
  await page.goto("/");
  const name = page.getByRole("banner").getByRole("link", { name: "Nothlir" });
  const state = page.getByRole("status");
  const askAgain = (language: typeof english) => page.getByRole("button", { name: language.texts["server.askAgain"] });

  await expectWorkingPage(page, english);
  expect(await leftEdge(name)).toBeLessThan(await leftEdge(languageButton(page, english)));
  expect(await leftEdge(state)).toBeLessThan(await leftEdge(askAgain(english)));

  await changeLanguage(page, english, hebrew);
  await expectWorkingPage(page, hebrew);
  expect(await leftEdge(name)).toBeGreaterThan(await leftEdge(languageButton(page, hebrew)));
  expect(await leftEdge(state)).toBeGreaterThan(await leftEdge(askAgain(hebrew)));
});

for (const { path, text } of pages) {
  test(`MAP-013: ${path} follows the light or dark setting of the device, and its text is easy to read`, async ({
    page,
    request,
  }) => {
    // The first page shows this tree too, in its list.
    const address = await createPage(request, path);
    const backgrounds: string[] = [];
    for (const colorScheme of ["light", "dark"] as const) {
      await page.emulateMedia({ colorScheme });
      await page.goto(address);
      await expectWorkingPage(page, english, text);
      backgrounds.push(await page.evaluate(() => getComputedStyle(document.body).backgroundColor));
      expect(await page.evaluate(lowContrastTexts), `texts of the ${colorScheme} page`).toEqual([]);

      await languageButton(page, english).click();
      await expect(page.getByRole("option", { name: hebrew.name })).toBeVisible();
      expect(await page.evaluate(lowContrastTexts), `texts of the ${colorScheme} page with an open list`).toEqual([]);
    }
    expect(backgrounds[0]).not.toBe(backgrounds[1]);
  });
}

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const { path, text } of pages) {
    test(`MAP-010: ${path} can't be moved sideways in any language`, async ({ page, request }) => {
      const address = await createPage(request, path);
      await page.goto(address);

      let current = english;
      for (const next of [english, ukrainian, hebrew]) {
        if (next !== current) {
          await changeLanguage(page, current, next);
        }
        await expectWorkingPage(page, next, text);

        // The browser counts everything that a user can reach by moving the page, also to the left in Hebrew.
        const width = await page.evaluate(() => document.documentElement.scrollWidth);
        expect(width, `width of the page in ${next.name}`).toBeLessThanOrEqual(360);
        current = next;
      }
    });
  }
});

/** Creates the tree and the person of the path, and returns the address of the page. */
async function createPage(request: APIRequestContext, path: string) {
  const tree = await createTree(request, longName);
  const person = await addPerson(request, tree.id, { ukrainian: longName, english: longName });
  return path.replace(":tree", tree.id).replace(":person", person.id);
}

/** The distance from the left edge of the screen. */
async function leftEdge(element: Locator) {
  return element.evaluate((node) => node.getBoundingClientRect().left);
}

/** The heading element is as wide as the page, so its own edges say nothing. The edges of its text do. */
function textEdges(heading: Locator) {
  return heading.evaluate((element) => {
    const text = document.createRange();
    text.selectNodeContents(element);
    const { left, right } = text.getBoundingClientRect();
    return { left, right };
  });
}
