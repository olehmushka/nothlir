import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { type UserEvent, userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";

type Schemas = components["schemas"];
type Tree = Schemas["Tree"];
type Person = Schemas["Person"];
type Name = Schemas["Name"];
type Form = Schemas["NameForm"];

const koval: Tree = {
  id: "0199a000-0000-7000-8000-000000000001",
  version: 1,
  name: "Koval",
  mainLanguage: "uk",
  secondLanguage: "en",
};

const ukrainian: Form = {
  language: "uk",
  script: "Cyrl",
  original: true,
  givenName: "Олена",
  surname: "Коваль",
  fullName: "Олена Коваль",
};
const english: Form = {
  language: "en",
  script: "Latn",
  original: false,
  givenName: "Olena",
  surname: "Koval",
  fullName: "Olena Koval",
};
const birth = nameWith("0199a000-0000-7000-8000-0000000000b1", "birth", [ukrainian, english]);
const married = nameWith("0199a000-0000-7000-8000-0000000000b2", "married", [
  { ...english, original: true, surname: "Bondar", fullName: "Olena Bondar" },
]);
const female: Schemas["Sex"] = { id: "0199a000-0000-7000-8000-0000000000c1", status: "open", version: 1, value: "female" };

const olena: Person = {
  id: "0199a000-0000-7000-8000-0000000000a1",
  version: 1,
  names: [birth, married],
  mainNameId: birth.id,
  sex: female,
};

const address = `/trees/${koval.id}/people/${olena.id}`;

let person: Person;
/** Every request that changes something: the method, the end of the address and the body. */
let sent: [string, string, unknown][];
// A test can put its own answer to a change here.
let instead: (() => Promise<Response>) | undefined;

const refuse = (code: string, status: number, more = {}) => Response.json({ code, ...more }, { status });

/** It keeps one person and compares versions, as the real server does. */
async function serve(request: Request): Promise<Response> {
  const { pathname, searchParams } = new URL(request.url);
  if (pathname === "/api/health") {
    return Response.json({ status: "ok" });
  }
  if (pathname === `/api/trees/${koval.id}`) {
    return Response.json(koval);
  }
  if (!pathname.startsWith(`/api${address}`)) {
    return refuse("not_found", 404);
  }
  if (pathname.endsWith("/tree-view")) {
    return Response.json({ people: [{ id: olena.id, generation: 0 }], parentages: [], unions: [] });
  }
  if (pathname.endsWith("/relatives")) {
    return Response.json({ people: [], parents: [], partners: [], children: [], siblings: [] });
  }
  if (request.method === "GET") {
    return Response.json(person);
  }
  const path = pathname.slice(`/api${address}`.length);
  const body: unknown = request.method === "DELETE" ? searchParams.get("version") : await request.json();
  sent.push([request.method, path, body]);
  return instead?.() ?? change(request.method, path, body);
}

function change(method: string, path: string, body: unknown): Response {
  if (path === "/main-name") {
    const { version, nameId } = body as Schemas["MainNameChoice"];
    if (version !== person.version) {
      return refuse("main_name_changed", 409, { person });
    }
    person = { ...person, version: version + 1, mainNameId: nameId };
    return Response.json(person);
  }
  if (path === "/sex") {
    const { seen, value } = body as Schemas["SexChange"];
    const { sex, ...rest } = person;
    if (seen?.id !== sex?.id || seen?.version !== sex?.version) {
      return refuse("sex_changed", 409, { sex });
    }
    person = value === undefined ? rest : { ...rest, sex: { ...female, version: (sex?.version ?? 0) + 1, value } };
    return Response.json(person);
  }
  if (method === "POST") {
    const { type, forms } = body as Schemas["NewName"];
    const name = nameWith(`0199a000-0000-7000-8000-0000000000d${String(person.names.length)}`, type, forms.map(saved));
    person = { ...person, names: [...person.names, name], mainNameId: person.mainNameId ?? name.id };
    return Response.json(person, { status: 201 });
  }
  const name = person.names.find(({ id }) => path === `/names/${id}`);
  if (name === undefined) {
    return refuse("not_found", 404);
  }
  const version = method === "DELETE" ? Number(body) : (body as Schemas["NameChange"]).version;
  if (version !== name.version) {
    return refuse("name_changed", 409, { name });
  }
  if (method === "DELETE") {
    replaceName(name, undefined);
    return Response.json(person);
  }
  const { type, forms } = body as Schemas["NameChange"];
  if (forms.length === 0) {
    return refuse("name_without_form", 422);
  }
  replaceName(name, { ...name, version: version + 1, type, forms: forms.map(saved) });
  return Response.json(person);
}

function saved(form: Schemas["NewNameForm"]): Form {
  const parts = [form.prefix, form.givenName, form.patronymic, form.surname, form.suffix];
  return { ...form, script: "Zyyy", fullName: form.fullName ?? parts.filter(Boolean).join(" ") };
}

/** What another window does: the page does not know about it. */
function replaceName(old: Name, next: Name | undefined) {
  const { mainNameId, ...rest } = person;
  const names = person.names.flatMap((name) => (name.id === old.id ? (next ?? []) : name));
  const main = names.find(({ id }) => id === mainNameId) ?? names[0];
  person = { ...rest, names, ...(main !== undefined && { mainNameId: main.id }) };
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  person = olena;
  sent = [];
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

async function open() {
  window.history.replaceState(null, "", address);
  render(<App />);
  await screen.findByRole("region", { name: "Sex" });
}

const section = (name: string) => within(screen.getByRole("region", { name }));
const button = (name: string) => screen.getByRole("button", { name });
const headingText = () => screen.getByRole("heading", { level: 2 }).textContent;

/** The fields of one form. Two forms can have the same language, so the place matters. */
function field(language: string, label: string, place = 0) {
  const form = screen.getAllByRole("group", { name: language })[place];
  if (form === undefined) {
    throw new Error(`There is no form ${String(place)} in ${language}`);
  }
  return within(form).getByRole<HTMLInputElement>("textbox", { name: label });
}

async function type(user: UserEvent, input: HTMLInputElement, text: string) {
  await user.clear(input);
  await user.type(input, text);
}

async function addLanguage(user: UserEvent, language: string) {
  await user.click(screen.getByRole("button", { name: /Add the name in another language/ }));
  await user.click(screen.getByRole("option", { name: language }));
}

async function save(user: UserEvent) {
  await user.click(button("Save"));
  await waitFor(() => {
    expect(screen.queryByRole("button", { name: "Save" })).toBeNull();
  });
}

test.each([
  ["Married name", "married", "Surname after marriage"],
  ["Religious name", "religious", "Surname"],
])("GEN-041: the user adds a %s with its forms", async (label, nameType, surnameLabel) => {
  const user = userEvent.setup();
  person = { ...olena, names: [birth] };
  await open();
  await user.click(button("Add a name"));
  await user.click(screen.getByRole("radio", { name: label }));
  await type(user, field("Ukrainian", "Given name"), "Олена");
  await type(user, field("Ukrainian", surnameLabel), "Бондар");
  await type(user, field("English", "Given name"), "Olena");
  await save(user);

  expect(sent).toEqual([
    [
      "POST",
      "/names",
      {
        type: nameType,
        forms: [
          { language: "uk", original: true, givenName: "Олена", surname: "Бондар" },
          { language: "en", original: false, givenName: "Olena" },
        ],
      },
    ],
  ]);
  expect(section(label).getByText("Олена Бондар")).toBeDefined();
  // The birth name stays the main one.
  expect(headingText()).toBe("Олена Коваль Olena Koval");
});

test("GEN-040: a person without a name gets their first one, and a birth name is offered", async () => {
  const user = userEvent.setup();
  person = { id: olena.id, version: 1, names: [] };
  await open();
  await user.click(button("Add a name"));
  expect(screen.getByRole<HTMLInputElement>("radio", { name: "Birth name" }).checked).toBe(true);
  await type(user, field("English", "Surname at birth"), "Koval");
  await save(user);

  expect(headingText()).toBe("Koval");
});

test("ONT-040, GEN-042: the user adds a second form in the same language", async () => {
  const user = userEvent.setup();
  await open();
  await user.click(section("Birth name").getByRole("button", { name: "Change" }));
  await addLanguage(user, "English");
  await type(user, field("English", "Given name", 1), "Helena");
  await save(user);

  expect(sent).toEqual([
    [
      "PUT",
      `/names/${birth.id}`,
      {
        version: 1,
        type: "birth",
        forms: [
          { language: "uk", original: true, givenName: "Олена", surname: "Коваль" },
          { language: "en", original: false, givenName: "Olena", surname: "Koval" },
          { language: "en", original: false, givenName: "Helena" },
        ],
      },
    ],
  ]);
  expect(headingText()).toBe("Олена Коваль Olena Koval");
  expect(section("Birth name").getByText("Helena")).toBeDefined();
});

test("ONT-040: the user chooses the original, and it stays when a form before it is removed", async () => {
  const user = userEvent.setup();
  await open();
  await user.click(section("Birth name").getByRole("button", { name: "Change" }));
  await addLanguage(user, "Polish");
  await type(user, field("Polish", "Given name"), "Helena");
  await user.click(screen.getByRole("radio", { name: "English: Olena Koval" }));
  await user.click(within(screen.getByRole("group", { name: "Ukrainian" })).getByRole("button", { name: "Remove this form" }));

  expect(screen.getByRole<HTMLInputElement>("radio", { name: "English: Olena Koval" }).checked).toBe(true);
  await save(user);
  expect(person.names[0]?.forms.map(({ language, original }) => [language, original])).toEqual([
    ["en", true],
    ["pl", false],
  ]);
});

test("ONT-040: when the original is removed, the first form becomes the original", async () => {
  const user = userEvent.setup();
  await open();
  await user.click(section("Birth name").getByRole("button", { name: "Change" }));
  await user.click(within(screen.getByRole("group", { name: "Ukrainian" })).getByRole("button", { name: "Remove this form" }));
  // A name has at least one form, so the last one can't be removed.
  expect(screen.queryByRole("button", { name: "Remove this form" })).toBeNull();
  await save(user);

  expect(person.names[0]?.forms.map(({ language, original }) => [language, original])).toEqual([["en", true]]);
});

test("GEN-040: a corrected full name and the parts without a field are kept", async () => {
  const user = userEvent.setup();
  const corrected = { ...english, original: true, fullName: "Koval Olena" };
  const imported = { ...ukrainian, original: false, patronymic: "Петрівна", fullName: "Олена Петрівна Коваль" };
  person = { ...olena, names: [{ ...birth, forms: [corrected, imported] }] };
  await open();
  await user.click(section("Birth name").getByRole("button", { name: "Change" }));
  await type(user, field("English", "Surname at birth"), "Kovalenko");
  await type(user, field("Ukrainian", "Surname at birth"), "Коваленко");

  expect(field("English", "Full name").value).toBe("Koval Olena");
  expect(field("Ukrainian", "Full name").value).toBe("Олена Петрівна Коваленко");
  await save(user);
  expect(person.names[0]?.forms).toMatchObject([
    { fullName: "Koval Olena", surname: "Kovalenko" },
    { fullName: "Олена Петрівна Коваленко", patronymic: "Петрівна" },
  ]);
});

test("GEN-015: the user chooses the main name, and the heading changes at once", async () => {
  const user = userEvent.setup();
  await open();
  expect(section("Birth name").getByText("Main name")).toBeDefined();
  await user.click(section("Married name").getByRole("button", { name: "Make it the main name" }));

  await waitFor(() => {
    expect(headingText()).toBe("Olena Bondar");
  });
  expect(sent).toEqual([["PUT", "/main-name", { version: 1, nameId: married.id }]]);
  expect(section("Married name").getByText("Main name")).toBeDefined();
  expect(section("Birth name").queryByText("Main name")).toBeNull();
});

test("MAP-009: after a newer choice of the main name, the user still can make their own", async () => {
  const user = userEvent.setup();
  await open();
  const religious = nameWith("0199a000-0000-7000-8000-0000000000b3", "religious", [{ ...english, original: true, fullName: "Hanna" }]);
  person = { ...olena, version: 2, names: [birth, married, religious], mainNameId: religious.id };
  await user.click(section("Married name").getByRole("button", { name: "Make it the main name" }));

  expect((await screen.findByRole("alert")).textContent).toContain("Hanna");
  expect(headingText()).toBe("Hanna");
  await user.click(section("Married name").getByRole("button", { name: "Make it the main name" }));

  await waitFor(() => {
    expect(headingText()).toBe("Olena Bondar");
  });
  expect(screen.queryByRole("alert")).toBeNull();
  expect(sent.map(([, , body]) => body)).toEqual([
    { version: 1, nameId: married.id },
    { version: 2, nameId: married.id },
  ]);
});

test("before a name is deleted, the page asks, and the question names it", async () => {
  const user = userEvent.setup();
  await open();
  await user.click(section("Married name").getByRole("button", { name: "Delete" }));
  const question = screen.getByRole("alertdialog", { name: "Delete the name Olena Bondar?" });
  await user.click(within(question).getByRole("button", { name: "Cancel" }));

  expect(screen.queryByRole("alertdialog")).toBeNull();
  expect(sent).toEqual([]);

  await user.click(section("Married name").getByRole("button", { name: "Delete" }));
  await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Delete" }));

  await waitFor(() => {
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });
  expect(screen.queryByRole("region", { name: "Married name" })).toBeNull();
  expect(sent).toEqual([["DELETE", `/names/${married.id}`, "1"]]);
});

test("GEN-040: the last name can be deleted too", async () => {
  const user = userEvent.setup();
  person = { ...olena, names: [birth] };
  await open();
  await user.click(section("Birth name").getByRole("button", { name: "Delete" }));
  await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Delete" }));

  expect(await screen.findByRole("heading", { level: 2, name: "Name unknown" })).toBeDefined();
});

test("MAP-009: a name that another window changed is not deleted before the user has seen it", async () => {
  const user = userEvent.setup();
  await open();
  replaceName(married, { ...married, version: 2, forms: [{ ...english, original: true, fullName: "Olena Bondarenko" }] });
  await user.click(section("Married name").getByRole("button", { name: "Delete" }));
  await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Delete" }));

  expect((await screen.findByRole("alert")).textContent).toContain("Olena Bondarenko");
  expect(person.names).toHaveLength(2);
  await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Delete" }));
  await waitFor(() => {
    expect(person.names).toHaveLength(1);
  });
  expect(sent.map(([, , version]) => version)).toEqual(["1", "2"]);
});

const newerMarried = () =>
  ({ ...married, version: 2, forms: [{ ...english, original: true, surname: "Levi", fullName: "Olena Levi" }] }) satisfies Name;

async function saveOverNewerName(user: UserEvent) {
  await open();
  await user.click(section("Married name").getByRole("button", { name: "Change" }));
  await type(user, field("English", "Surname after marriage"), "Mine");
  replaceName(married, newerMarried());
  await user.click(button("Save"));
  expect(within(await screen.findByRole("alert")).getByText("Olena Levi")).toBeDefined();
  expect(field("English", "Full name").value).toBe("Olena Mine");
  expect(person.names[1]).toEqual(newerMarried());
}

test("MAP-009: after a refused save, the user can save their own name on top of the newer one", async () => {
  const user = userEvent.setup();
  await saveOverNewerName(user);
  await save(user);

  expect(person.names[1]).toMatchObject({ version: 3, forms: [{ fullName: "Olena Mine" }] });
  expect(screen.queryByRole("alert")).toBeNull();
});

test("MAP-009: after a refused save, the user can keep the newer name", async () => {
  const user = userEvent.setup();
  await saveOverNewerName(user);
  await user.click(button("Use the newer values"));

  expect(section("Married name").getByText("Olena Levi")).toBeDefined();
  expect(screen.queryByRole("textbox")).toBeNull();
  expect(sent).toHaveLength(1);
});

test("MAP-009: when the page reads a newer name while the user types, the next save is still refused", async () => {
  const user = userEvent.setup();
  person = { ...olena, mainNameId: married.id };
  await open();
  await user.click(section("Married name").getByRole("button", { name: "Change" }));
  await type(user, field("English", "Given name"), "Mine");
  replaceName(married, newerMarried());
  act(() => {
    window.dispatchEvent(new Event("visibilitychange"));
  });
  await screen.findByRole("heading", { level: 2, name: "Olena Levi" });
  expect(field("English", "Given name").value).toBe("Mine");
  await user.click(button("Save"));

  expect(await screen.findByRole("alert")).toBeDefined();
  expect(person.names[1]).toEqual(newerMarried());
});

test("MAP-009: when another window deleted the name, the page says so and keeps what the user typed", async () => {
  const user = userEvent.setup();
  await open();
  await user.click(section("Married name").getByRole("button", { name: "Change" }));
  await type(user, field("English", "Given name"), "Mine");
  replaceName(married, undefined);
  await user.click(button("Save"));

  expect((await screen.findByRole("alert")).textContent).toContain("does not exist any more");
  expect(field("English", "Given name").value).toBe("Mine");
  await user.click(button("Cancel"));
  expect(screen.queryByRole("region", { name: "Married name" })).toBeNull();
});

test.each([
  ["Male", { seen: { id: female.id, version: 1 }, value: "male" }],
  ["Unknown", { seen: { id: female.id, version: 1 } }],
])("GEN-019: the user changes the sex to %s", async (label, body) => {
  const user = userEvent.setup();
  await open();
  await user.click(section("Sex").getByRole("button", { name: "Change" }));
  await user.click(screen.getByRole("radio", { name: label }));
  await save(user);

  expect(sent).toEqual([["PUT", "/sex", body]]);
  expect(section("Sex").getByText(label)).toBeDefined();
});

test.each([
  ["another sex", { ...female, version: 2, value: "other" } as const, "Other"],
  ["no sex", undefined, "Unknown"],
])("MAP-009: when another window chose %s, the page shows it and the user decides", async (_case, newer, text) => {
  const user = userEvent.setup();
  await open();
  await user.click(section("Sex").getByRole("button", { name: "Change" }));
  await user.click(screen.getByRole("radio", { name: "Male" }));
  // Without a sex, the field is left out of the JSON.
  person = { ...person, sex: newer };
  await user.click(button("Save"));

  expect(within(await screen.findByRole("alert")).getByText(text)).toBeDefined();
  expect(screen.getByRole<HTMLInputElement>("radio", { name: "Male" }).checked).toBe(true);
  await save(user);
  expect(person.sex?.value).toBe("male");
});

test("a second press while saving does not add the name twice", async () => {
  let answer: (() => void) | undefined;
  const user = userEvent.setup();
  await open();
  await user.click(button("Add a name"));
  await type(user, field("English", "Given name"), "Hanna");
  instead = () =>
    new Promise((resolve) => {
      answer = () => {
        resolve(change("POST", "/names", sent[0]?.[2]));
      };
    });
  fireEvent.click(button("Save"));
  fireEvent.click(button("Save"));
  await user.click(button("Save"));
  await waitFor(() => {
    expect(answer).toBeDefined();
  });
  answer?.();

  await waitFor(() => {
    expect(screen.queryByRole("button", { name: "Save" })).toBeNull();
  });
  expect(sent).toHaveLength(1);
});

test("what the user types while the server saves is not lost", async () => {
  let answer: (() => void) | undefined;
  const user = userEvent.setup();
  await open();
  await user.click(section("Married name").getByRole("button", { name: "Change" }));
  await type(user, field("English", "Given name"), "First");
  instead = () =>
    new Promise((resolve) => {
      answer = () => {
        resolve(change("PUT", `/names/${married.id}`, sent[0]?.[2]));
      };
    });
  await user.click(button("Save"));
  await type(user, field("English", "Given name"), "Second");
  await waitFor(() => {
    expect(answer).toBeDefined();
  });
  instead = undefined;
  answer?.();
  await waitFor(() => {
    expect(person.names[1]?.version).toBe(2);
  });
  // The page needs a moment after the answer.
  await waitFor(async () => {
    await user.click(button("Save"));
    expect(person.names[1]).toMatchObject({ version: 3, forms: [{ givenName: "Second" }] });
  });
});

test("when the server can't be reached, the page says so and keeps what the user typed", async () => {
  const user = userEvent.setup();
  instead = () => Promise.reject(new TypeError("Failed to fetch"));
  await open();
  await user.click(section("Married name").getByRole("button", { name: "Make it the main name" }));
  expect((await screen.findByRole("alert")).textContent).toBe("The server does not answer. Try again.");

  await user.click(section("Married name").getByRole("button", { name: "Change" }));
  await type(user, field("English", "Given name"), "Mine");
  await user.click(button("Save"));
  expect((await screen.findByRole("alert")).textContent).toContain("What you typed is still here.");
  expect(field("English", "Given name").value).toBe("Mine");
});

test("the form explains why the server refuses a name without a text", async () => {
  const user = userEvent.setup();
  await open();
  await user.click(section("Married name").getByRole("button", { name: "Change" }));
  await user.clear(field("English", "Given name"));
  await user.clear(field("English", "Surname after marriage"));
  await user.click(button("Save"));

  expect((await screen.findByRole("alert")).textContent).toBe("Write the name in at least one language.");
});

test("the focus goes back to the button after a form closes", async () => {
  const user = userEvent.setup();
  await open();
  await user.click(section("Married name").getByRole("button", { name: "Change" }));
  await user.click(button("Cancel"));

  expect(document.activeElement).toBe(section("Married name").getByRole("button", { name: "Change" }));
});
