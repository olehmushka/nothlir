import { expect, type Locator, test } from "@playwright/test";

import { changeLanguage, english, expectWorkingPage, hebrew, ukrainian } from "./languages";

// Add every new page here, so that MAP-010 is checked for it too.
const paths = ["/"];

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

test.describe("on a phone", () => {
  test.use({ viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true });

  for (const path of paths) {
    test(`MAP-010: ${path} can't be moved sideways in any language`, async ({ page }) => {
      await page.goto(path);

      let current = english;
      for (const next of [english, ukrainian, hebrew]) {
        if (next !== current) {
          await changeLanguage(page, current, next);
        }
        await expectWorkingPage(page, next);

        // The browser counts everything that a user can reach by moving the page, also to the left in Hebrew.
        const width = await page.evaluate(() => document.documentElement.scrollWidth);
        expect(width, `width of the page in ${next.name}`).toBeLessThanOrEqual(360);
        current = next;
      }
    });
  }
});

/** The heading element is as wide as the page, so its own edges say nothing. The edges of its text do. */
function textEdges(heading: Locator) {
  return heading.evaluate((element) => {
    const text = document.createRange();
    text.selectNodeContents(element);
    const { left, right } = text.getBoundingClientRect();
    return { left, right };
  });
}
