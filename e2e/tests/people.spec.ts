import { expect, type Locator, test } from "@playwright/test";

import { changeLanguage, english, expectWorkingPage, hebrew } from "./languages";
import { addPerson } from "./people";
import { createTree, newName } from "./trees";

test("ONT-040, MAP-012: in Hebrew, the page of a person goes from right to left, and the names keep their direction", async ({
  page,
  request,
}) => {
  const tree = await createTree(request, newName("Koval"));
  const person = await addPerson(request, tree.id, { ukrainian: "Олена Коваль", english: "Olena Koval" });
  await page.goto(`/trees/${tree.id}/people/${person.id}`);
  await changeLanguage(page, english, hebrew);
  await expectWorkingPage(page, hebrew, "sex.heading");

  const heading = page.getByRole("heading", { level: 1 });
  const first = heading.getByText("Олена Коваль");
  const second = heading.getByText("Olena Koval");
  // The main name comes first, so in Hebrew it is on the right.
  expect((await letterEdges(first)).first).toBeGreaterThan((await letterEdges(second)).last);
  for (const name of [first, second]) {
    const { first: start, last: end } = await letterEdges(name);
    expect(start).toBeLessThan(end);
  }
  const middle = await page.evaluate(() => window.innerWidth / 2);
  expect((await letterEdges(first)).first).toBeGreaterThan(middle);
});

/** The left edges of the first and the last letter on the screen. */
function letterEdges(name: Locator) {
  return name.evaluate((element) => {
    const text = element.firstChild;
    const length = text?.textContent?.length ?? 0;
    if (text === null || length === 0) {
      throw new Error("The name has no text");
    }
    const leftOf = (index: number) => {
      const letter = document.createRange();
      letter.setStart(text, index);
      letter.setEnd(text, index + 1);
      return letter.getBoundingClientRect().left;
    };
    return { first: leftOf(0), last: leftOf(length - 1) };
  });
}
