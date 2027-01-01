import { act, cleanup, render, screen, within } from "@testing-library/react";
import { type UserEvent, userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";

type Tree = components["schemas"]["Tree"];
type Person = components["schemas"]["Person"];
type ListedPerson = components["schemas"]["ListedPerson"];
type NameForm = components["schemas"]["NameForm"];

const koval: Tree = {
  id: "0199a000-0000-7000-8000-000000000001",
  version: 1,
  name: "Koval",
  mainLanguage: "uk",
  secondLanguage: "en",
};
const address = `/trees/${koval.id}/people`;

const olena = listed(1, "Олена Коваль", "Olena Koval");
const taras = listed(2, "Тарас Шевчук", "Taras Shevchuk");
const nameless: ListedPerson = { id: idOf(3) };

// A small server. "parts" are the parts of the whole list, and a filter gives one part with the names that hold the text.
let parts: ListedPerson[][];
let asked: { nameStart: string | null; after: string | null }[];
// A test can put its own answer here.
let instead: ((request: Request, url: URL) => Promise<Response> | undefined) | undefined;

function serve(request: Request): Promise<Response> {
  const url = new URL(request.url);
  if (url.pathname === "/api/health") {
    return Promise.resolve(Response.json({ status: "ok" }));
  }
  const isList = url.pathname === `/api${address}` && request.method === "GET";
  if (isList) {
    asked.push({ nameStart: url.searchParams.get("nameStart"), after: url.searchParams.get("after") });
  }
  const special = instead?.(request, url);
  if (special !== undefined) {
    return special;
  }
  if (url.pathname === `/api/trees/${koval.id}`) {
    return Promise.resolve(Response.json(koval));
  }
  if (isList) {
    return Promise.resolve(Response.json(partFor(url.searchParams)));
  }
  const [id, part] = url.pathname.slice(`/api${address}/`.length).split("/");
  if (part === "tree-view") {
    return Promise.resolve(Response.json({ people: [{ id, generation: 0 }], parentages: [], unions: [] }));
  }
  if (part === "relatives") {
    return Promise.resolve(Response.json({ people: [], parents: [], partners: [], children: [], siblings: [] }));
  }
  const person = parts.flat().find((one) => one.id === id);
  return Promise.resolve(
    person ? Response.json(whole(person)) : Response.json({ code: "not_found" }, { status: 404 }),
  );
}

function partFor(query: URLSearchParams) {
  const nameStart = query.get("nameStart");
  if (nameStart !== null) {
    const people = parts.flat().filter(({ name }) => name?.fullName.toLowerCase().includes(nameStart.toLowerCase()));
    return { people };
  }
  const index = Number(query.get("after") ?? 0);
  return { people: parts[index] ?? [], ...(index + 1 < parts.length && { next: String(index + 1) }) };
}

function idOf(number: number) {
  return `0199a000-0000-7000-8000-${String(number).padStart(12, "0")}`;
}

function form(language: string, fullName: string): NameForm {
  return { language, script: language === "uk" ? "Cyrl" : "Latn", original: language === "uk", fullName };
}

function listed(number: number, ukrainian: string, english: string): ListedPerson {
  return { id: idOf(number), name: form("uk", ukrainian), secondName: form("en", english) };
}

function whole({ id, name, secondName }: ListedPerson): Person {
  const forms = [name, secondName].filter((one) => one !== undefined);
  if (forms.length === 0) {
    return { id, version: 1, names: [] };
  }
  const nameId = idOf(900);
  return { id, version: 1, mainNameId: nameId, names: [{ id: nameId, status: "open", version: 1, type: "birth", forms }] };
}

// jsdom has no layout, so a test says by itself that the user has moved to the end of the list.
let observers: Set<IntersectionObserverCallback>;

class FakeObserver {
  constructor(private readonly callback: IntersectionObserverCallback) {}
  observe() {
    observers.add(this.callback);
  }
  disconnect() {
    observers.delete(this.callback);
  }
}

function moveToEnd() {
  act(() => {
    for (const callback of [...observers]) {
      callback([{ isIntersecting: true } as IntersectionObserverEntry], {} as IntersectionObserver);
    }
  });
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  parts = [[olena, taras, nameless]];
  asked = [];
  instead = undefined;
  observers = new Set();
  vi.stubGlobal("fetch", serve);
  vi.stubGlobal("IntersectionObserver", FakeObserver);
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function open(path = address) {
  window.history.replaceState(null, "", path);
  return render(<App />);
}

const findField = () => screen.findByRole<HTMLInputElement>("searchbox", { name: /start of a given name or surname/ });
const rows = () => within(screen.getByRole("listbox", { name: "People" })).getAllByRole("option");
const texts = () => rows().map((row) => row.textContent);

async function expectRows(expected: string[]) {
  await vi.waitFor(() => {
    expect(texts()).toEqual(expected);
  });
}

async function type(user: UserEvent, text: string) {
  const field = await findField();
  await user.clear(field);
  await user.type(field, text);
}

test("the page of a tree leads to the list", async () => {
  const user = userEvent.setup();
  open(`/trees/${koval.id}`);
  await user.click(await screen.findByRole("link", { name: "People" }));

  expect(window.location.pathname).toBe(address);
  expect(await screen.findByRole("heading", { level: 1, name: "People" })).toBeDefined();
});

test("GEN-050, MAP-012: the list shows the names in the main and the second language, in the order of the server", async () => {
  open();

  await expectRows(["Олена Коваль Olena Koval", "Тарас Шевчук Taras Shevchuk", "Name unknown"]);
  const names = [...(rows()[0]?.querySelectorAll("bdi") ?? [])];
  expect(names.map(({ lang, textContent }) => [lang, textContent])).toEqual([
    ["uk", "Олена Коваль"],
    ["en", "Olena Koval"],
  ]);
});

test("a person in the list opens the tree around them with the panel", async () => {
  const user = userEvent.setup();
  open();
  await user.click(await screen.findByRole("option", { name: /Taras/ }));

  expect(await screen.findByRole("heading", { level: 2, name: /Taras/ })).toBeDefined();
  expect(window.location.pathname + window.location.search).toBe(
    `/trees/${koval.id}?around=${taras.id}&person=${taras.id}`,
  );
});

test("GEN-050: the list loads the next part when the user moves down, and stops after the last one", async () => {
  parts = [[olena], [taras], [nameless]];
  open();
  await expectRows(["Олена Коваль Olena Koval"]);
  expect(asked).toHaveLength(1);

  moveToEnd();
  await expectRows(["Олена Коваль Olena Koval", "Тарас Шевчук Taras Shevchuk"]);
  moveToEnd();
  await expectRows(["Олена Коваль Olena Koval", "Тарас Шевчук Taras Shevchuk", "Name unknown"]);
  moveToEnd();

  expect(asked.map(({ after }) => after)).toEqual([null, "1", "2"]);
});

test("GEN-050: a person who moved to a later part while the list was read is shown once, in the later place", async () => {
  parts = [[olena, taras], [nameless, olena]];
  open();
  await expectRows(["Олена Коваль Olena Koval", "Тарас Шевчук Taras Shevchuk"]);
  moveToEnd();

  await expectRows(["Тарас Шевчук Taras Shevchuk", "Name unknown", "Олена Коваль Olena Koval"]);
});

test("when the next part can't be read, the list stays and the user can try again", async () => {
  const user = userEvent.setup();
  parts = [[olena], [taras]];
  instead = (_request, url) => (url.searchParams.has("after") ? Promise.reject(new TypeError("Failed")) : undefined);
  open();
  await expectRows(["Олена Коваль Olena Koval"]);
  moveToEnd();

  expect((await screen.findByRole("alert")).textContent).toContain("The page could not read this from the server.");
  expect(rows()).toHaveLength(1);
  // The list must not ask by itself again and again.
  moveToEnd();
  expect(asked).toHaveLength(2);

  instead = undefined;
  await user.click(screen.getByRole("button", { name: "Try again" }));
  await expectRows(["Олена Коваль Olena Koval", "Тарас Шевчук Taras Shevchuk"]);
  expect(screen.queryByRole("alert")).toBeNull();
});

test("GEN-051: the start of a name filters the list, and the server is asked only after the last letter", async () => {
  const user = userEvent.setup();
  open();
  await expectRows(["Олена Коваль Olena Koval", "Тарас Шевчук Taras Shevchuk", "Name unknown"]);
  await type(user, " шев ");

  await expectRows(["Тарас Шевчук Taras Shevchuk"]);
  expect(asked.map(({ nameStart }) => nameStart)).toEqual([null, "шев"]);
  await user.clear(await findField());
  await expectRows(["Олена Коваль Olena Koval", "Тарас Шевчук Taras Shevchuk", "Name unknown"]);
  expect(window.location.search).toBe("");
});

test.each([
  ["en", "Nobody has a name that starts with this."],
  ["uk", "Немає нікого, чиє ім’я чи прізвище так починається."],
  ["he", "אין אף אחד ששמו מתחיל כך."],
])("GEN-051, MAP-011: in %s, the page says that nobody is found", async (language, text) => {
  localStorage.setItem("nothlir.language", language);
  open(`${address}?name=zzz`);

  const message = await screen.findByText(text);
  // A screen reader says it too.
  expect(message.closest("[aria-live=polite]")).not.toBeNull();
  expect(screen.getByRole("searchbox")).toBeDefined();
  expect(screen.queryByRole("listbox")).toBeNull();
});

test("the filter is in the address, and 'back' from a person returns to the same list", async () => {
  const user = userEvent.setup();
  open();
  const pages = window.history.length;
  await type(user, "шев");
  await expectRows(["Тарас Шевчук Taras Shevchuk"]);
  expect(new URLSearchParams(window.location.search).get("name")).toBe("шев");
  // Each filter must not be a page of its own for "back".
  expect(window.history.length).toBe(pages);

  await user.click(screen.getByRole("option", { name: /Taras/ }));
  await screen.findByRole("heading", { level: 2, name: /Taras/ });
  act(() => {
    window.history.back();
  });

  expect((await findField()).value).toBe("шев");
  await expectRows(["Тарас Шевчук Taras Shevchuk"]);
});

test("a slow answer to an older question never replaces a newer one", async () => {
  const user = userEvent.setup();
  let answerOld: ((response: Response) => void) | undefined;
  // This server also answers a question that the page has stopped.
  instead = (_request, url) =>
    url.searchParams.get("nameStart") === "ко"
      ? new Promise((resolve) => {
          answerOld = resolve;
        })
      : undefined;
  open();
  await type(user, "ко");
  await vi.waitFor(() => {
    expect(answerOld).toBeDefined();
  });
  await type(user, "шев");
  await expectRows(["Тарас Шевчук Taras Shevchuk"]);

  await act(async () => {
    answerOld?.(Response.json({ people: [olena] }));
    await new Promise((resolve) => setTimeout(resolve, 50));
  });
  expect(texts()).toEqual(["Тарас Шевчук Taras Shevchuk"]);
});

test("an empty tree offers to add the first person", async () => {
  const user = userEvent.setup();
  parts = [[]];
  open();

  expect(await screen.findByText("There are no people in this tree yet.")).toBeDefined();
  expect(screen.queryByRole("searchbox")).toBeNull();
  await user.click(screen.getByRole("link", { name: "Add the first person" }));
  expect(window.location.pathname).toBe(`${address}/new`);
});

test("a person who was just added is in the right place in the list", async () => {
  const user = userEvent.setup();
  const added = listed(4, "Ганна Мельник", "Hanna Melnyk");
  instead = (request) => {
    if (request.method !== "POST") {
      return undefined;
    }
    parts = [[olena, added, taras]];
    return Promise.resolve(Response.json(whole(added), { status: 201 }));
  };
  parts = [[olena, taras]];
  open();
  await expectRows(["Олена Коваль Olena Koval", "Тарас Шевчук Taras Shevchuk"]);
  await user.click(screen.getByRole("link", { name: "Add a person" }));
  await user.click(await screen.findByRole("button", { name: "Add a person" }));
  await screen.findByRole("heading", { level: 2, name: /Hanna/ });
  const seen = watchRows();
  act(() => {
    window.history.back();
  });

  await expectRows(["Олена Коваль Olena Koval", "Ганна Мельник Hanna Melnyk", "Тарас Шевчук Taras Shevchuk"]);
  // The old list must not be there first, not even for a moment.
  expect(seen()).toEqual([3]);
});

test("a person who was just changed is in the right place in the list", async () => {
  const user = userEvent.setup();
  const changed = { ...olena, name: form("uk", "Олена Ющенко") };
  instead = (request) => {
    if (request.method !== "PUT") {
      return undefined;
    }
    parts = [[taras, changed]];
    return Promise.resolve(Response.json(whole(changed)));
  };
  parts = [[olena, taras]];
  open();
  await user.click(await screen.findByRole("option", { name: /Olena/ }));
  await user.click((await screen.findAllByRole("button", { name: "Change" }))[0] as HTMLElement);
  await user.click(screen.getByRole("button", { name: "Save" }));
  await screen.findByRole("heading", { level: 2, name: /Ющенко/ });
  act(() => {
    window.history.back();
  });

  await screen.findByRole("heading", { level: 1, name: "People" });
  await vi.waitFor(() => {
    // The first list that the page shows is already the new one.
    expect(screen.getByRole("listbox")).toBeDefined();
  });
  expect(texts()).toEqual(["Тарас Шевчук Taras Shevchuk", "Олена Ющенко Olena Koval"]);
});

test("when the page can't read the list, it says so and can try again", async () => {
  const user = userEvent.setup();
  instead = (_request, url) => (url.pathname === `/api${address}` ? Promise.reject(new TypeError("Failed")) : undefined);
  open();
  await screen.findByRole("alert");
  instead = undefined;
  await user.click(screen.getByRole("button", { name: "Try again" }));

  await expectRows(["Олена Коваль Olena Koval", "Тарас Шевчук Taras Shevchuk", "Name unknown"]);
});

test("an unknown tree has no list", async () => {
  open("/trees/0199a000-0000-7000-8000-00000000000f/people");

  expect(await screen.findByRole("heading", { level: 1, name: "Page not found" })).toBeDefined();
});

/** Remembers how many rows each list that appears on the page has, without the same number twice in a row. */
function watchRows() {
  const counts: number[] = [];
  const observer = new MutationObserver(() => {
    const count = document.querySelectorAll("[role=listbox] [role=option]").length;
    if (count > 0 && counts.at(-1) !== count) {
      counts.push(count);
    }
  });
  observer.observe(document.body, { childList: true, subtree: true });
  return () => {
    observer.disconnect();
    return counts;
  };
}
