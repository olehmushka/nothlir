import { cleanup, render, screen, within } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";

type Tree = components["schemas"]["Tree"];
type Person = components["schemas"]["Person"];
type Name = components["schemas"]["Name"];
type Form = components["schemas"]["NameForm"];

const koval: Tree = {
  id: "0199a000-0000-7000-8000-000000000001",
  version: 1,
  name: "Koval",
  mainLanguage: "uk",
  secondLanguage: "en",
};

const ukrainian: Form = { language: "uk", script: "Cyrl", original: true, fullName: "Олена Коваль" };
const english: Form = { language: "en", script: "Latn", original: false, fullName: "Olena Koval" };
const birth = nameWith("0199a000-0000-7000-8000-0000000000b1", "birth", [ukrainian, english]);

const olena: Person = {
  id: "0199a000-0000-7000-8000-0000000000a1",
  version: 1,
  names: [birth],
  mainNameId: birth.id,
  sex: { id: "0199a000-0000-7000-8000-0000000000c1", status: "open", version: 1, value: "female" },
};

const address = `/trees/${koval.id}/people/${olena.id}`;

let tree: Tree;
let person: Person;
let instead: ((path: string) => Promise<Response> | undefined) | undefined;

function serve(request: Request): Promise<Response> {
  const path = new URL(request.url).pathname;
  if (path === "/api/health") {
    return Promise.resolve(Response.json({ status: "ok" }));
  }
  const special = instead?.(path);
  if (special !== undefined) {
    return special;
  }
  if (path === `/api/trees/${koval.id}`) {
    return Promise.resolve(Response.json(tree));
  }
  if (path.endsWith("/tree-view")) {
    return Promise.resolve(Response.json({ people: [{ id: olena.id, generation: 0 }], parentages: [], unions: [] }));
  }
  if (path.endsWith("/relatives")) {
    return Promise.resolve(Response.json({ people: [], parents: [], partners: [], children: [], siblings: [] }));
  }
  if (path === `/api${address}`) {
    return Promise.resolve(Response.json(person));
  }
  return Promise.resolve(Response.json({ code: "not_found" }, { status: 404 }));
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  tree = koval;
  person = olena;
  instead = undefined;
  vi.stubGlobal("fetch", serve);
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function nameWith(id: string, type: Name["type"], forms: Form[]): Name {
  return { id, status: "open", version: 1, type, forms };
}

function open(path = address) {
  window.history.replaceState(null, "", path);
  return render(<App />);
}

/** The names in the heading, each with its language. */
async function namesInHeading() {
  const heading = await screen.findByRole("heading", { level: 2 });
  return [...heading.querySelectorAll("bdi")].map((name) => [name.lang, name.textContent]);
}

/** Everything under the heading of a name: each language with its form. */
function formsUnder(heading: HTMLElement) {
  const section = heading.closest("section");
  if (section === null) {
    throw new Error("The heading is not in a section");
  }
  const languages = within(section).getAllByRole("term");
  const forms = within(section).getAllByRole("definition");
  return languages.map((language, index) => [language.textContent, forms[index]?.textContent]);
}

test("ONT-040: the heading shows the main name in the main and the second language of the tree", async () => {
  open();

  expect(await namesInHeading()).toEqual([
    ["uk", "Олена Коваль"],
    ["en", "Olena Koval"],
  ]);
  // A screen reader must not read the two names as one word.
  expect(screen.getByRole("heading", { level: 2, name: "Олена Коваль Olena Koval" })).toBeDefined();
});

test.each([
  ["the second language", [ukrainian], [["uk", "Олена Коваль"]]],
  ["the main language", [{ ...english, original: true }], [["en", "Olena Koval"]]],
  [
    "both languages",
    [{ language: "he", script: "Hebr", original: true, fullName: "אולנה קובל" }],
    [["he", "אולנה קובל"]],
  ],
  [
    "the main language, but the second one has a form",
    [{ language: "pl", script: "Latn", original: true, fullName: "Ołena Kowal" }, english],
    [
      ["pl", "Ołena Kowal"],
      ["en", "Olena Koval"],
    ],
  ],
  [
    "the main language, and the original is not the first form of the second one",
    [{ ...english, fullName: "Helena Koval" }, { ...english, original: true }],
    [
      ["en", "Olena Koval"],
      ["en", "Helena Koval"],
    ],
  ],
] as [string, Form[], string[][]][])(
  "ONT-040: without a form in %s, the heading shows the original, and never twice",
  async (_case, forms, expected) => {
    person = { ...olena, names: [{ ...birth, forms }] };
    open();

    expect(await namesInHeading()).toEqual(expected);
  },
);

test("ONT-040: in a tree with one language, the heading shows one form", async () => {
  tree = { id: koval.id, version: 1, name: "Koval", mainLanguage: "en" };
  open();

  expect(await namesInHeading()).toEqual([["en", "Olena Koval"]]);
});

test("GEN-042: the heading shows the first form that was added in a language", async () => {
  person = { ...olena, names: [{ ...birth, forms: [ukrainian, english, { ...english, fullName: "Helena Koval" }] }] };
  open();

  expect((await namesInHeading())[1]).toEqual(["en", "Olena Koval"]);
});

test("GEN-015: the heading shows the name that the server calls the main one", async () => {
  const married = nameWith("0199a000-0000-7000-8000-0000000000b2", "married", [
    { ...ukrainian, fullName: "Олена Бондар" },
  ]);
  person = { ...olena, names: [birth, married], mainNameId: married.id };
  open();

  expect(await namesInHeading()).toEqual([["uk", "Олена Бондар"]]);
});

test("ONT-040: all names are shown with their types and all their forms", async () => {
  person = {
    ...olena,
    names: [
      { ...birth, forms: [ukrainian, english, { ...english, fullName: "Helena Koval" }] },
      nameWith("0199a000-0000-7000-8000-0000000000b2", "married", [{ ...english, original: true, fullName: "Olena Bondar" }]),
      nameWith("0199a000-0000-7000-8000-0000000000b3", "religious", [
        { language: "he", script: "Hebr", original: true, fullName: "חנה" },
      ]),
    ],
  };
  open();

  expect(formsUnder(await screen.findByRole("heading", { level: 3, name: "Birth name" }))).toEqual([
    ["Ukrainian (original)", "Олена Коваль"],
    ["English", "Olena Koval"],
    ["English", "Helena Koval"],
  ]);
  expect(formsUnder(screen.getByRole("heading", { level: 3, name: "Married name" }))).toEqual([
    ["English (original)", "Olena Bondar"],
  ]);
  expect(formsUnder(screen.getByRole("heading", { level: 3, name: "Religious name" }))).toEqual([
    ["Hebrew (original)", "חנה"],
  ]);
  // MAP-012: the name keeps its own direction, and a screen reader knows its language.
  const religious = screen.getByText("חנה");
  expect(religious.tagName).toBe("BDI");
  expect(religious.lang).toBe("he");
});

test.each([
  ["female", "Female"],
  ["male", "Male"],
  ["other", "Other"],
] as const)("the page shows the sex %s", async (value, text) => {
  person = { ...olena, sex: { id: "0199a000-0000-7000-8000-0000000000c1", status: "open", version: 1, value } };
  open();

  const heading = await screen.findByRole("heading", { level: 3, name: "Sex" });
  expect(heading.nextElementSibling?.textContent).toBe(text);
});

test.each([
  ["en", "Name unknown", "Sex", "Unknown"],
  ["uk", "Ім’я невідоме", "Стать", "Невідома"],
  ["he", "השם אינו ידוע", "מין", "לא ידוע"],
])("GEN-019: in %s, a person without a name and a sex has a text for both", async (language, name, sex, unknown) => {
  localStorage.setItem("nothlir.language", language);
  person = { id: olena.id, version: 1, names: [] };
  open();

  expect(await screen.findByRole("heading", { level: 2, name })).toBeDefined();
  expect(screen.getByRole("heading", { level: 3, name: sex }).nextElementSibling?.textContent).toBe(unknown);
});

test.each([
  ["an unknown person", "0199a000-0000-7000-8000-00000000000f", "not_found", 404],
  ["something that is not an ID", "something", "bad_request", 400],
])("the address of %s says that the person is not in the tree", async (_case, id, code, status) => {
  instead = (asked) =>
    asked === `/api/trees/${koval.id}` ? undefined : Promise.resolve(Response.json({ code }, { status }));
  open(`/trees/${koval.id}/people/${id}`);

  expect(await screen.findByText("This person is not in the tree.")).toBeDefined();
  expect(screen.getByRole("link", { name: "Show the tree around the first person" })).toBeDefined();
});

test("the address of a person in an unknown tree shows that there is no such page", async () => {
  open(`/trees/0199a000-0000-7000-8000-00000000000f/people/${olena.id}`);

  expect(await screen.findByRole("heading", { level: 1, name: "Page not found" })).toBeDefined();
});

test.each([
  ["tree", `/api/trees/${koval.id}`],
  ["person", `/api${address}`],
])("when the page can't read the %s, it says so and can try again", async (_case, broken) => {
  const user = userEvent.setup();
  instead = (path) => (path === broken ? Promise.reject(new TypeError("Failed to fetch")) : undefined);
  open();

  expect((await screen.findByRole("alert")).textContent).toContain("The page could not read this from the server.");
  instead = undefined;
  await user.click(screen.getByRole("button", { name: "Try again" }));

  expect(await namesInHeading()).toHaveLength(2);
  expect(screen.queryByRole("alert")).toBeNull();
});
