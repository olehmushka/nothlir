import { expect, type Page, test } from "@playwright/test";

import { recordsOf, restartServer } from "./compose";
import { english } from "./languages";
import { personHeading, section } from "./people";
import { newName } from "./trees";

const { texts } = english;

// This is the main path of E002. playwright.config.ts runs it after all other tests, because it restarts the server.
test("ONT-040, GEN-015, GEN-041, GEN-051, MAP-006: recorded people are still there after a restart, and each change has a record", async ({
  page,
}) => {
  // The test waits for the server to stop and start.
  test.setTimeout(120_000);
  const start = Date.now();
  const treeName = newName("Koval");
  const heading = personHeading(page);
  const rows = page.getByRole("listbox").getByRole("option");
  const find = page.getByRole("searchbox", { name: texts["people.find"] });
  const save = page.getByRole("button", { name: texts["tree.save"] });
  const birth = section(page, texts["name.birth"]);
  const married = section(page, texts["name.married"]);
  const religious = section(page, texts["name.religious"]);
  const sex = section(page, texts["sex.heading"]);

  await test.step("create a tree", async () => {
    await page.goto("/");
    await page.getByRole("link", { name: /^Create/ }).click();
    await page.getByRole("textbox", { name: texts["tree.name"] }).fill(treeName);
    await page.getByRole("button", { name: texts["trees.create"] }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(treeName);
  });
  const tree = new URL(page.url()).pathname.split("/").at(-1) ?? "";

  await test.step("add Olena with her birth name in two languages and her sex", async () => {
    await page.getByRole("link", { name: texts["people.addFirst"] }).click();
    await fillForm(page, "Ukrainian", texts["name.surnameAtBirth"], "Олена", "Коваль");
    await fillForm(page, "English", texts["name.surnameAtBirth"], "Olena", "Koval");
    await page.getByText(texts["sex.female"], { exact: true }).click();
    await page.getByRole("button", { name: texts["person.add"] }).click();
    // KIN-026: the tree opens around her. A press on her card opens the panel.
    await page.getByRole("main").getByRole("button", { name: "Олена Коваль Olena Koval" }).click();
    await expect(heading).toHaveText("Олена Коваль Olena Koval");
    await expect(birth.getByRole("definition")).toHaveText(["Олена Коваль", "Olena Koval"]);
    await expect(sex.getByText(texts["sex.female"], { exact: true })).toBeVisible();
  });

  await test.step("add her married name, which does not become the main one by itself", async () => {
    await page.getByRole("button", { name: texts["name.add"], exact: true }).click();
    await fillForm(page, "Ukrainian", texts["name.surnameAfterMarriage"], "Олена", "Бондар");
    await save.click();
    await expect(married.getByRole("definition")).toHaveText(["Олена Бондар"]);
    await expect(heading).toHaveText("Олена Коваль Olena Koval");
  });

  await test.step("change the married name: add its English form", async () => {
    await married.getByRole("button", { name: texts["person.change"] }).click();
    await page.getByRole("button", { name: texts["name.addForm"] }).click();
    await page.getByRole("searchbox").fill("engl");
    await page.getByRole("option", { name: "English" }).click();
    await fillForm(page, "English", texts["name.surnameAfterMarriage"], "Olena", "Bondar");
    await save.click();
    await expect(married.getByRole("definition")).toHaveText(["Олена Бондар", "Olena Bondar"]);
  });

  await test.step("make the married name the main one", async () => {
    await married.getByRole("button", { name: texts["name.makeMain"] }).click();
    await expect(heading).toHaveText("Олена Бондар Olena Bondar");
  });

  await test.step("add her religious name", async () => {
    await page.getByRole("button", { name: texts["name.add"], exact: true }).click();
    await page.getByText(texts["name.religious"], { exact: true }).click();
    await fillForm(page, "Ukrainian", texts["name.surname"], "Єлена", "");
    await save.click();
    await expect(religious.getByRole("definition")).toHaveText(["Єлена"]);
  });

  await test.step("add Taras without a sex", async () => {
    await page.goto(`/trees/${tree}/people/new`);
    await fillForm(page, "Ukrainian", texts["name.surnameAtBirth"], "Тарас", "Шевчук");
    await page.getByRole("button", { name: texts["person.add"] }).click();
    await expect(heading).toHaveText("Тарас Шевчук");
    await expect(sex.getByText(texts["sex.unknown"], { exact: true })).toBeVisible();
  });

  /** Goes from the first page to Olena, and checks everything on the way. */
  const findOlena = async () => {
    await page.goto("/");
    await page.getByRole("link", { name: treeName }).click();
    await page.getByRole("link", { name: texts["people.heading"], exact: true }).click();
    await expect(rows).toHaveText(["Олена Бондар Olena Bondar", "Тарас Шевчук"]);
    // The list shows her married name, but the start of her birth name finds her too, in both languages.
    for (const nameStart of ["ков", "KOV"]) {
      await find.fill(nameStart);
      await expect(rows).toHaveText(["Олена Бондар Olena Bondar"]);
      await find.fill("");
      await expect(rows).toHaveCount(2);
    }
    await find.fill("kov");
    await expect(rows).toHaveCount(1);
    await rows.first().click();

    await expect(heading).toHaveText("Олена Бондар Olena Bondar");
    await expect(birth.getByRole("definition")).toHaveText(["Олена Коваль", "Olena Koval"]);
    await expect(married.getByRole("definition")).toHaveText(["Олена Бондар", "Olena Bondar"]);
    await expect(married.getByText(texts["name.main"], { exact: true })).toBeVisible();
    await expect(religious.getByRole("definition")).toHaveText(["Єлена"]);
    await expect(sex.getByText(texts["sex.female"], { exact: true })).toBeVisible();
  };
  await test.step("find Olena by the start of her birth name", findOlena);

  await test.step("restart the server, and find everything again", async () => {
    restartServer();
    await findOlena();
  });

  await test.step("read the record of each change", () => {
    const records = recordsOf(tree);
    expect(records.map(({ command, before }) => ({ command, before }))).toEqual([
      { command: "create_tree", before: null },
      { command: "add_person", before: null },
      { command: "add_name", before: null },
      {
        command: "change_name",
        before: expect.objectContaining({
          type: "married",
          forms: [expect.objectContaining({ language: "uk", fullName: "Олена Бондар" })],
        }),
      },
      // There is no main name in the value before, because nobody had chosen one.
      { command: "choose_main_name", before: { version: 1 } },
      { command: "add_name", before: null },
      { command: "add_person", before: null },
    ]);
    // There is no sign-in yet, so one user makes all changes.
    expect(new Set(records.map(({ user }) => user)).size).toBe(1);
    expect(records[0]?.user).toMatch(/^[0-9a-f-]{36}$/);
    for (const { time } of records) {
      expect(Date.parse(time)).toBeGreaterThanOrEqual(start);
      expect(Date.parse(time)).toBeLessThanOrEqual(Date.now());
    }
  });
});

/** Types the parts of a name in one language. The full name is made from them. */
async function fillForm(page: Page, language: string, surnameLabel: string, givenName: string, surname: string) {
  const form = page.getByRole("group", { name: language, exact: true });
  await form.getByRole("textbox", { name: texts["name.givenName"], exact: true }).fill(givenName);
  await form.getByRole("textbox", { name: surnameLabel, exact: true }).fill(surname);
}
