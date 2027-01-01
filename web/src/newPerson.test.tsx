import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { type UserEvent, userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";

type Tree = components["schemas"]["Tree"];
type NewPerson = components["schemas"]["NewPerson"];
type Person = components["schemas"]["Person"];

const koval: Tree = {
  id: "0199a000-0000-7000-8000-000000000001",
  version: 1,
  name: "Koval",
  mainLanguage: "uk",
  secondLanguage: "en",
};

const peoplePath = `/trees/${koval.id}/people`;
const personId = "0199a000-0000-7000-8000-0000000000a1";

let tree: Tree;
let sent: NewPerson[];
// A test can put its own answer to a new person here.
let instead: (() => Promise<Response>) | undefined;

async function serve(request: Request): Promise<Response> {
  const path = new URL(request.url).pathname;
  if (path === "/api/health") {
    return Response.json({ status: "ok" });
  }
  if (path === `/api/trees/${koval.id}`) {
    return Response.json(tree);
  }
  if (path === `/api/trees/${koval.id}/first-person`) {
    return Response.json({});
  }
  if (path === `/api${peoplePath}` && request.method === "POST") {
    sent.push((await request.json()) as NewPerson);
    return instead?.() ?? Response.json(saved(), { status: 201 });
  }
  if (path.endsWith("/tree-view")) {
    return Response.json({ people: [{ id: personId, generation: 0 }], parentages: [], unions: [] });
  }
  if (path.endsWith("/relatives")) {
    return Response.json({ people: [], parents: [], partners: [], children: [], siblings: [] });
  }
  if (path === `/api${peoplePath}/${personId}`) {
    return Response.json(saved());
  }
  return Response.json({ code: "not_found" }, { status: 404 });
}

/** The page of the new person only has to open here, so their name does not matter. */
function saved(): Person {
  return { id: personId, version: 1, names: [] };
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  tree = koval;
  sent = [];
  instead = undefined;
  vi.stubGlobal("fetch", serve);
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function open() {
  window.history.replaceState(null, "", `${peoplePath}/new`);
  return render(<App />);
}

const formIn = (language: string) => screen.findByRole("group", { name: language });

async function field(language: string, label: string) {
  return within(await formIn(language)).getByRole<HTMLInputElement>("textbox", { name: label });
}

async function type(user: UserEvent, language: string, label: string, text: string) {
  const input = await field(language, label);
  await user.clear(input);
  await user.type(input, text);
}

const saveButton = () => screen.getByRole("button", { name: "Add a person" });

async function save(user: UserEvent) {
  await user.click(saveButton());
  await screen.findByRole("heading", { level: 2, name: "Name unknown" });
}

async function addLanguage(user: UserEvent, language: string) {
  await user.click(screen.getByRole("button", { name: /Add the name in another language/ }));
  await user.click(screen.getByRole("option", { name: language }));
}

test("the page of an empty tree leads to the form", async () => {
  const user = userEvent.setup();
  window.history.replaceState(null, "", `/trees/${koval.id}`);
  render(<App />);
  await user.click(await screen.findByRole("link", { name: "Add the first person" }));

  expect(window.location.pathname).toBe(`${peoplePath}/new`);
  expect(await screen.findByRole("heading", { level: 1, name: "Add a person" })).toBeDefined();
});

test("TRE-009: the form has fields for the main and then the second language of the tree", async () => {
  tree = { ...koval, mainLanguage: "en", secondLanguage: "he" };
  open();

  await formIn("English");
  const inputs = screen.getAllByRole("textbox").map((input) => input.closest("fieldset")?.textContent);
  expect(inputs).toHaveLength(6);
  expect(inputs[0]).toContain("English");
  expect(inputs[3]).toContain("Hebrew");
});

test("TRE-009: in a tree with one language, the form has fields for this one", async () => {
  tree = { id: koval.id, version: 1, name: "Koval", mainLanguage: "en" };
  open();

  await formIn("English");
  expect(screen.getAllByRole("textbox")).toHaveLength(3);
});

test("TRE-009, ONT-045: the user adds a form in any other language, and types in it at once", async () => {
  const user = userEvent.setup();
  open();
  await type(user, "Ukrainian", "Given name", "Марія");
  await addLanguage(user, "Polish");

  expect(document.activeElement).toBe(await field("Polish", "Given name"));
  await user.keyboard("Maria");
  await save(user);

  expect(sent).toEqual([
    {
      names: [
        {
          type: "birth",
          forms: [
            { language: "uk", original: true, givenName: "Марія" },
            { language: "pl", original: false, givenName: "Maria" },
          ],
        },
      ],
    },
  ]);
});

test("GEN-040: the full name follows the given name and the surname", async () => {
  const user = userEvent.setup();
  open();
  const full = await field("English", "Full name");

  await type(user, "English", "Surname at birth", " Koval ");
  expect(full.value).toBe("Koval");
  await type(user, "English", "Given name", "Olena");
  expect(full.value).toBe("Olena Koval");
  await type(user, "English", "Given name", "Helena");
  expect(full.value).toBe("Helena Koval");
  expect((await field("Ukrainian", "Full name")).value).toBe("");
});

test("GEN-040: a corrected full name stays as the user wrote it", async () => {
  const user = userEvent.setup();
  open();
  await type(user, "English", "Given name", "Olena");
  await type(user, "English", "Full name", "Koval Olena");
  await type(user, "English", "Surname at birth", "Kovalenko");

  expect((await field("English", "Full name")).value).toBe("Koval Olena");
  await save(user);
  expect(sent[0]?.names?.[0]?.forms).toEqual([
    { language: "en", original: true, givenName: "Olena", surname: "Kovalenko", fullName: "Koval Olena" },
  ]);
});

test("GEN-040: a full name that the user made empty follows the parts again", async () => {
  const user = userEvent.setup();
  open();
  await type(user, "English", "Given name", "Olena");
  const full = await field("English", "Full name");
  await user.clear(full);
  expect(full.value).toBe("");
  await user.tab();

  expect(full.value).toBe("Olena");
  await type(user, "English", "Surname at birth", "Koval");
  expect(full.value).toBe("Olena Koval");
});

test.each([
  ["en", "Surname at birth"],
  ["uk", "Прізвище при народженні"],
  ["he", "שם משפחה מלידה"],
])("GEN-041, MAP-011: in %s, the label says that the surname is the one at birth", async (language, label) => {
  localStorage.setItem("nothlir.language", language);
  open();

  expect(await screen.findAllByRole("textbox", { name: label })).toHaveLength(2);
});

test("ONT-040: the first form with text is the original, and a language without text is not sent", async () => {
  const user = userEvent.setup();
  open();
  await type(user, "Ukrainian", "Given name", "  ");
  await type(user, "English", "Given name", "Olena");
  expect(screen.queryByRole("radiogroup", { name: "Which form is the original?" })).toBeNull();
  await save(user);

  expect(sent[0]?.names?.[0]?.forms).toEqual([{ language: "en", original: true, givenName: "Olena" }]);
});

test("ONT-040: the user chooses another form as the original", async () => {
  const user = userEvent.setup();
  open();
  await type(user, "Ukrainian", "Given name", "Олена");
  await type(user, "English", "Given name", "Olena");
  const choice = within(screen.getByRole("radiogroup", { name: "Which form is the original?" }));

  expect(choice.getByRole<HTMLInputElement>("radio", { name: "Ukrainian: Олена" }).checked).toBe(true);
  await user.click(choice.getByRole("radio", { name: "English: Olena" }));
  await save(user);

  expect(sent[0]?.names?.[0]?.forms.map(({ language, original }) => [language, original])).toEqual([
    ["uk", false],
    ["en", true],
  ]);
});

test("ONT-040: when the chosen original loses its text, the first form with text is the original again", async () => {
  const user = userEvent.setup();
  open();
  await type(user, "Ukrainian", "Given name", "Олена");
  await type(user, "English", "Given name", "Olena");
  await user.click(screen.getByRole("radio", { name: "English: Olena" }));
  await user.clear(await field("English", "Given name"));
  await save(user);

  expect(sent[0]?.names?.[0]?.forms).toEqual([{ language: "uk", original: true, givenName: "Олена" }]);
});

test("GEN-019, GEN-040: a person can be saved without a name and a sex", async () => {
  const user = userEvent.setup();
  open();
  await formIn("English");

  const sex = within(screen.getByRole("radiogroup", { name: "Sex" }));
  expect(sex.getByRole<HTMLInputElement>("radio", { name: "Unknown" }).checked).toBe(true);
  await save(user);
  expect(sent).toEqual([{ names: [] }]);
});

test.each([
  ["Female", "female"],
  ["Male", "male"],
  ["Other", "other"],
])("the user chooses the sex %s", async (label, value) => {
  const user = userEvent.setup();
  open();
  await user.click(await screen.findByRole("radio", { name: label }));
  await save(user);

  expect(sent).toEqual([{ names: [], sex: value }]);
});

test("GEN-019: the user can make the sex unknown again", async () => {
  const user = userEvent.setup();
  open();
  await user.click(await screen.findByRole("radio", { name: "Female" }));
  await user.click(screen.getByRole("radio", { name: "Unknown" }));
  await save(user);

  expect(sent).toEqual([{ names: [] }]);
});

test("ONT-041: nothing fills in a surname, also not after the sex and a surname in another language", async () => {
  const user = userEvent.setup();
  open();
  await type(user, "Ukrainian", "Surname at birth", "Ковальський");
  await type(user, "English", "Given name", "Olena");
  await user.click(screen.getByRole("radio", { name: "Female" }));

  expect((await field("Ukrainian", "Surname at birth")).value).toBe("Ковальський");
  expect((await field("English", "Surname at birth")).value).toBe("");
});

test("after saving, the tree opens around the person with the panel, and 'back' does not go to the form again", async () => {
  const user = userEvent.setup();
  open();
  await type(user, "English", "Given name", "Olena");
  const pages = window.history.length;
  await user.keyboard("{Enter}");

  await screen.findByRole("heading", { level: 2, name: "Name unknown" });
  expect(window.location.pathname + window.location.search).toBe(
    `/trees/${koval.id}?around=${personId}&person=${personId}`,
  );
  expect(window.history.length).toBe(pages);
});

test("a second press while saving does not add the person twice", async () => {
  let answer: ((response: Response) => void) | undefined;
  instead = () =>
    new Promise((resolve) => {
      answer = resolve;
    });
  const user = userEvent.setup();
  open();
  await type(user, "English", "Given name", "Olena");
  // Two presses at the same moment, and one later.
  fireEvent.click(saveButton());
  fireEvent.click(saveButton());
  await user.click(saveButton());
  await vi.waitFor(() => {
    expect(sent).toHaveLength(1);
  });
  answer?.(Response.json(saved(), { status: 201 }));

  await screen.findByRole("heading", { level: 2, name: "Name unknown" });
  expect(sent).toHaveLength(1);
});

test.each([
  ["does not answer", () => Promise.reject(new TypeError("Failed to fetch")), "The server does not answer."],
  [
    "refuses",
    () => Promise.resolve(Response.json({ code: "internal_error" }, { status: 500 })),
    "The server could not do this.",
  ],
])("when the server %s, the page says so and keeps what the user typed", async (_case, problem, text) => {
  const user = userEvent.setup();
  instead = problem;
  open();
  await type(user, "English", "Given name", "Olena");
  await type(user, "English", "Full name", "Koval Olena");
  await user.click(screen.getByRole("radio", { name: "Female" }));
  await user.click(saveButton());

  expect((await screen.findByRole("alert")).textContent).toContain(text);
  expect((await field("English", "Given name")).value).toBe("Olena");
  expect((await field("English", "Full name")).value).toBe("Koval Olena");
  expect(screen.getByRole<HTMLInputElement>("radio", { name: "Female" }).checked).toBe(true);

  instead = undefined;
  await save(user);
  expect(sent).toHaveLength(2);
  expect(sent[1]).toEqual(sent[0]);
});

test("an unknown tree has no form", async () => {
  window.history.replaceState(null, "", "/trees/0199a000-0000-7000-8000-00000000000f/people/new");
  render(<App />);

  expect(await screen.findByRole("heading", { level: 1, name: "Page not found" })).toBeDefined();
});
