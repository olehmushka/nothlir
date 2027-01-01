import { type CDPSession, expect, type Page, test } from "@playwright/test";

import { lowContrastTexts } from "./contrast";
import { addFamily, family } from "./family";
import { changeLanguage, english, expectWorkingPage, hebrew, type Language } from "./languages";
import { createTree, newName } from "./trees";

type Person = (typeof family)[keyof typeof family];
interface Point {
  x: number;
  y: number;
}

const everyone = Object.values(family);
const phone = { viewport: { width: 360, height: 640 }, isMobile: true, hasTouch: true };

const card = (page: Page, { ukrainian, english }: Person) =>
  page.getByRole("main").getByRole("button", { name: `${ukrainian} ${english}` });
const button = (page: Page, { texts }: Language, text: "view.larger" | "view.smaller" | "view.everyone") =>
  page.getByRole("button", { name: texts[text], exact: true });

/** Where the tree is, and how large it is. */
const viewOf = (page: Page) =>
  page.locator(".tree-moving").evaluate((tree) => {
    const { a, e, f } = new DOMMatrix(getComputedStyle(tree).transform);
    return { k: a, x: e, y: f };
  });

/** The place and the size of the page itself. These must never change. */
const pageView = (page: Page) =>
  page.evaluate(() => {
    const main = document.querySelector("main");
    const inside = document.querySelector(".tree-window");
    return [window.scrollX, window.scrollY, main?.scrollLeft, main?.scrollTop, inside?.scrollLeft, inside?.scrollTop, window.visualViewport?.scale];
  });
const stillPage = [0, 0, 0, 0, 0, 0, 1];

async function openFamily(page: Page, treeId: string, language: Language) {
  await page.goto(`/trees/${treeId}`);
  if (language !== english) {
    await changeLanguage(page, english, language);
  }
  await expectWorkingPage(page, language, "view.parents");
  await expect(card(page, family.ann)).toBeVisible();
}

/** Moves fingers over the screen. Each finger has its way from one point to another. */
async function moveFingers(touch: CDPSession, ways: [from: Point, to: Point][]) {
  const steps = 8;
  const at = (step: number) =>
    ways.map(([from, to], id) => ({
      id,
      x: from.x + ((to.x - from.x) * step) / steps,
      y: from.y + ((to.y - from.y) * step) / steps,
    }));
  await touch.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: at(0) });
  for (let step = 1; step <= steps; step++) {
    await touch.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: at(step) });
  }
  await touch.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
}

/** The library of the cards waits a little for a late click, and then the page must still be the same. */
async function expectStillTree(page: Page, treeId: string) {
  await page.waitForTimeout(200);
  const { pathname, search } = new URL(page.url());
  // Nobody was chosen.
  expect(pathname + search).toBe(`/trees/${treeId}`);
}

async function middleOf(page: Page, person: Person): Promise<Point> {
  const box = await card(page, person).boundingBox();
  if (box === null) {
    throw new Error(`The page does not show ${person.english}`);
  }
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}

for (const language of [english, hebrew]) {
  test.describe(`on a phone in ${language.name}`, () => {
    test.use(phone);

    test("KIN-025, KIN-026: the person in the middle is visible at the start and can be read", async ({
      page,
      request,
    }) => {
      const tree = await createTree(request, newName("Koval"));
      await addFamily(request, tree.id);
      await openFamily(page, tree.id, language);

      await expect(card(page, family.ann)).toBeInViewport({ ratio: 1 });
      const name = card(page, family.ann).getByText(family.ann.ukrainian, { exact: true });
      expect((await viewOf(page)).k).toBe(1);
      expect(await name.evaluate((text) => parseFloat(getComputedStyle(text).fontSize))).toBeGreaterThanOrEqual(16);
      expect(await page.evaluate(lowContrastTexts)).toEqual([]);
    });

    test("KIN-025, MAP-010: one finger moves the tree, two fingers zoom it, and the page stays", async ({
      page,
      request,
    }) => {
      const tree = await createTree(request, newName("Koval"));
      await addFamily(request, tree.id);
      await openFamily(page, tree.id, language);
      const touch = await page.context().newCDPSession(page);
      const before = await viewOf(page);

      // The finger starts on a card. This is a movement and not a press.
      const ann = await middleOf(page, family.ann);
      await moveFingers(touch, [[ann, { x: ann.x - 40, y: ann.y - 90 }]]);
      const moved = await viewOf(page);
      expect(moved.k).toBe(before.k);
      expect(moved.x - before.x).toBeCloseTo(-40, 0);
      expect(moved.y - before.y).toBeCloseTo(-90, 0);
      // The label of a row moves only up and down.
      await expect(page.getByText(language.texts["view.sameGeneration"], { exact: true })).toBeInViewport({ ratio: 0.999 });
      await expectStillTree(page, tree.id);

      await moveFingers(touch, [
        [{ x: 170, y: 300 }, { x: 110, y: 300 }],
        [{ x: 210, y: 300 }, { x: 270, y: 300 }],
      ]);
      expect((await viewOf(page)).k).toBeGreaterThan(moved.k * 1.5);
      await moveFingers(touch, [
        [{ x: 60, y: 300 }, { x: 160, y: 300 }],
        [{ x: 320, y: 300 }, { x: 220, y: 300 }],
      ]);
      expect((await viewOf(page)).k).toBeLessThan(moved.k);
      await expectStillTree(page, tree.id);
      expect(await pageView(page)).toEqual(stillPage);
    });

    test("a finger that moves a little still presses a card", async ({ page, request }) => {
      const tree = await createTree(request, newName("Koval"));
      await addFamily(request, tree.id);
      await openFamily(page, tree.id, language);
      const touch = await page.context().newCDPSession(page);
      const ann = await middleOf(page, family.ann);
      await moveFingers(touch, [[ann, { x: ann.x + 3, y: ann.y + 2 }]]);

      await expect(page).toHaveURL(/[?&]person=/);
    });

    test("KIN-025: 'show everyone' fits the whole tree into the window", async ({ page, request }) => {
      const tree = await createTree(request, newName("Koval"));
      await addFamily(request, tree.id);
      await openFamily(page, tree.id, language);
      await button(page, language, "view.everyone").tap();

      for (const person of everyone) {
        // The browser does not calculate the share exactly.
        await expect(card(page, person)).toBeInViewport({ ratio: 0.999 });
      }
      expect(await pageView(page)).toEqual(stillPage);
    });
  });

  test.describe(`with the keyboard in ${language.name}`, () => {
    // The window is so small that most cards are outside.
    test.use({ viewport: { width: 400, height: 400 } });

    test("KIN-025: every card can be reached, and the one with the focus is visible", async ({ page, request }) => {
      const tree = await createTree(request, newName("Koval"));
      await addFamily(request, tree.id);
      await openFamily(page, tree.id, language);
      await button(page, language, "view.everyone").focus();

      const reached = new Set<string>();
      for (let step = 0; step < everyone.length; step++) {
        await page.keyboard.press("Tab");
        const focused = page.locator(".person-card:focus");
        await expect(focused).toBeInViewport({ ratio: 0.999 });
        // Nothing may lie over it, such as the buttons.
        await expect
          .poll(() =>
            focused.evaluate((element) => {
              const { left, right, top, bottom } = element.getBoundingClientRect();
              const corners = [left + 8, right - 8].flatMap((x) => [top + 8, bottom - 8].map((y) => [x, y] as const));
              return corners.every(([x, y]) => element.contains(document.elementFromPoint(x, y)));
            }),
          )
          .toBe(true);
        reached.add(await focused.innerText());
      }
      expect(reached.size).toBe(9);
      expect(await pageView(page)).toEqual(stillPage);
    });
  });
}

test("the mouse moves the tree and the wheel zooms it at the pointer, and a small movement is still a press", async ({
  page,
  request,
}) => {
  const tree = await createTree(request, newName("Koval"));
  await addFamily(request, tree.id);
  await openFamily(page, tree.id, english);
  const before = await viewOf(page);
  const ann = await middleOf(page, family.ann);

  await page.mouse.move(ann.x, ann.y);
  await page.mouse.down();
  await page.mouse.move(ann.x - 30, ann.y + 60, { steps: 5 });
  await page.mouse.up();
  const moved = await viewOf(page);
  expect([moved.x - before.x, moved.y - before.y, moved.k]).toEqual([-30, 60, 1]);
  await expectStillTree(page, tree.id);

  await page.mouse.wheel(0, -200);
  await expect.poll(async () => (await viewOf(page)).k).toBeGreaterThan(1.2);
  const after = await middleOf(page, family.ann);
  expect(Math.hypot(after.x - ann.x + 30, after.y - ann.y - 60)).toBeLessThan(2);
  // At the limit, the wheel with Ctrl must not zoom the page instead.
  await page.keyboard.down("Control");
  for (let turn = 0; turn < 5; turn++) {
    await page.mouse.wheel(0, -500);
  }
  await page.keyboard.up("Control");
  await expect.poll(async () => (await viewOf(page)).k).toBe(2);
  expect(await pageView(page)).toEqual(stillPage);

  await page.mouse.down();
  await page.mouse.move(ann.x - 27, ann.y + 62);
  await page.mouse.up();
  await expect(page).toHaveURL(/[?&]person=/);
});

for (const reducedMotion of ["reduce", "no-preference"] as const) {
  test(`the buttons ${reducedMotion === "reduce" ? "jump" : "glide"} when the system asks for "${reducedMotion}"`, async ({
    page,
    request,
  }) => {
    await page.emulateMedia({ reducedMotion });
    const tree = await createTree(request, newName("Koval"));
    await addFamily(request, tree.id);
    await openFamily(page, tree.id, english);
    // It counts the sizes that the tree has on its way.
    await page.locator(".tree-moving").evaluate((element) => {
      const sizes = new Set<string>();
      new MutationObserver(() => {
        sizes.add((element as HTMLElement).style.transform);
        element.setAttribute("data-sizes", String(sizes.size));
      }).observe(element, { attributeFilter: ["style"] });
    });
    await button(page, english, "view.smaller").click();

    await expect.poll(async () => (await viewOf(page)).k).toBeCloseTo(1 / 1.4);
    const sizes = Number(await page.locator(".tree-moving").getAttribute("data-sizes"));
    if (reducedMotion === "reduce") {
      expect(sizes).toBe(1);
    } else {
      expect(sizes).toBeGreaterThan(2);
    }
    await button(page, english, "view.larger").click();
    await expect.poll(async () => (await viewOf(page)).k).toBeCloseTo(1);
  });
}
