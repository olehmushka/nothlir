import { act, cleanup, render, screen, within } from "@testing-library/react";
import { type UserEvent, userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";

type Tree = components["schemas"]["Tree"];

const koval: Tree = {
  id: "0199a000-0000-7000-8000-000000000001",
  version: 1,
  name: "Koval",
  mainLanguage: "uk",
  secondLanguage: "en",
};

// A small server that keeps trees in memory. A test can put its own answer in "instead".
let trees: Tree[];
let instead: ((request: Request) => Promise<Response> | undefined) | undefined;
let sent: { method: string; path: string; body: unknown }[];

const noConnection = () => Promise.reject(new TypeError("Failed to fetch"));

async function serve(request: Request): Promise<Response> {
  const path = new URL(request.url).pathname;
  if (path === "/api/health") {
    return Response.json({ status: "ok" });
  }
  const special = instead?.(request);
  if (special !== undefined) {
    return special;
  }
  const id = path.split("/")[3];
  const tree = trees.find((one) => one.id === id);
  if (request.method === "GET") {
    if (id === undefined) {
      return Response.json({ trees });
    }
    return tree ? Response.json(tree) : Response.json({ code: "not_found" }, { status: 404 });
  }
  const body = (await request.json()) as Tree;
  sent.push({ method: request.method, path, body });
  if (body.name.trim() === "") {
    return Response.json({ code: "tree_name_empty" }, { status: 422 });
  }
  if (body.mainLanguage === body.secondLanguage) {
    return Response.json({ code: "languages_equal" }, { status: 422 });
  }
  if (request.method === "POST") {
    const created = { ...body, id: "0199a000-0000-7000-8000-000000000002", version: 1 };
    trees.push(created);
    return Response.json(created, { status: 201 });
  }
  if (tree === undefined) {
    return Response.json({ code: "not_found" }, { status: 404 });
  }
  if (body.version !== tree.version) {
    return Response.json({ code: "tree_changed", tree }, { status: 409 });
  }
  return Response.json(replaceTree({ ...body, id: tree.id, version: tree.version + 1 }));
}

function replaceTree(next: Tree) {
  trees = trees.map((one) => (one.id === next.id ? next : one));
  return next;
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  trees = [];
  instead = undefined;
  sent = [];
  vi.stubGlobal("fetch", serve);
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

function open(path: string) {
  window.history.replaceState(null, "", path);
  return render(<App />);
}

const nameField = () => screen.findByRole<HTMLInputElement>("textbox", { name: "Name of the tree" });
const languageButton = (label: string) => screen.getByRole("button", { name: new RegExp(`${label} for names`) });
/** The line at the top of the window has the name of the tree on all its pages. */
const nameAtTop = (name: string) => within(screen.getByRole("banner")).findByText(name);
const save = () => screen.getByRole("button", { name: "Save" });

async function chooseLanguage(user: UserEvent, label: string, language: string) {
  await user.click(languageButton(label));
  await user.click(screen.getByRole("option", { name: language }));
}

async function type(user: UserEvent, text: string) {
  const field = await nameField();
  await user.clear(field);
  await user.type(field, text);
}

test("a user without trees sees an offer to create the first one", async () => {
  const user = userEvent.setup();
  open("/");

  expect(await screen.findByText("You have no trees yet.")).toBeDefined();
  await user.click(screen.getByRole("link", { name: "Create the first tree" }));

  expect(window.location.pathname).toBe("/trees/new");
  expect(await nameField()).toBeDefined();
});

test("the user sees their trees and opens one", async () => {
  const user = userEvent.setup();
  trees = [koval, { ...koval, id: "0199a000-0000-7000-8000-000000000003", name: "לוי" }];
  open("/");

  const names = (await screen.findAllByRole("listitem")).map((item) => item.textContent);
  expect(names).toEqual(["Koval", "לוי"]);
  // MAP-012: each name keeps its own direction.
  expect(screen.getByText("לוי").tagName).toBe("BDI");
  expect(screen.queryByText("You have no trees yet.")).toBeNull();
  await user.click(screen.getByRole("link", { name: "Koval" }));

  expect(window.location.pathname).toBe(`/trees/${koval.id}`);
  expect(await screen.findByRole("heading", { level: 1, name: "Koval" })).toBeDefined();
});

test("TRE-009: a new tree starts with Ukrainian and English, and its page opens after it is created", async () => {
  const user = userEvent.setup();
  open("/trees/new");

  expect(languageButton("Main language").textContent).toBe("Ukrainian");
  expect(languageButton("Second language").textContent).toBe("English");
  await type(user, "Shevchuk");
  await user.click(screen.getByRole("button", { name: "Create a tree" }));

  expect(await screen.findByRole("heading", { level: 1, name: "Shevchuk" })).toBeDefined();
  expect(window.location.pathname).toBe("/trees/0199a000-0000-7000-8000-000000000002");
  expect(sent).toEqual([
    { method: "POST", path: "/api/trees", body: { name: "Shevchuk", mainLanguage: "uk", secondLanguage: "en" } },
  ]);
});

test("TRE-009: the list begins with Ukrainian and English, and has every language of ISO 639-1", async () => {
  const user = userEvent.setup();
  open("/trees/new");

  await user.click(languageButton("Main language"));
  const main = screen.getAllByRole("option").map((option) => option.textContent);
  expect(main.slice(0, 2)).toEqual(["Ukrainian", "English"]);
  expect(main).toHaveLength(183);
  expect(new Set(main).size).toBe(183);
  await user.keyboard("{Escape}");

  await user.click(languageButton("Second language"));
  const second = screen.getAllByRole("option").map((option) => option.textContent);
  expect(second.slice(0, 3)).toEqual(["No second language", "Ukrainian", "English"]);
  expect(second).toHaveLength(184);
});

test("TRE-009: the user finds another language by its name, and chooses no second one", async () => {
  const user = userEvent.setup();
  open("/trees/new");

  await type(user, "Nowak");
  await user.click(languageButton("Main language"));
  await user.type(screen.getByRole("searchbox", { name: "Find a language" }), "poli");
  expect(screen.getAllByRole("option").map((option) => option.textContent)).toEqual(["Polish"]);
  await user.click(screen.getByRole("option", { name: "Polish" }));
  await chooseLanguage(user, "Second language", "No second language");
  await user.click(screen.getByRole("button", { name: "Create a tree" }));

  await user.click(await screen.findByRole("link", { name: "Settings" }));
  expect(sent.map(({ body }) => body)).toEqual([{ name: "Nowak", mainLanguage: "pl" }]);
  expect(languageButton("Main language").textContent).toBe("Polish");
  expect(languageButton("Second language").textContent).toBe("No second language");
});

test("MAP-011: the names of languages are in the language of the interface", async () => {
  localStorage.setItem("nothlir.language", "uk");
  open("/trees/new");

  expect((await screen.findByRole("button", { name: /Основна мова/ })).textContent).toBe("українська");
  expect(screen.getByRole("button", { name: /Друга мова/ }).textContent).toBe("англійська");
});

test("a language that is not in ISO 639-1 is shown and kept", async () => {
  const user = userEvent.setup();
  trees = [{ ...koval, mainLanguage: "rue" }];
  open(`/trees/${koval.id}/settings`);

  await type(user, "Dukhnovych");
  expect(languageButton("Main language").textContent).toBe("Rusyn");
  await user.click(save());

  expect(await screen.findByText("Saved")).toBeDefined();
  expect(trees[0]).toMatchObject({ name: "Dukhnovych", mainLanguage: "rue" });
});

test("the user changes the name and the languages of a tree", async () => {
  const user = userEvent.setup();
  trees = [koval];
  open(`/trees/${koval.id}/settings`);

  await type(user, "Koval and Levi");
  await chooseLanguage(user, "Second language", "Hebrew");
  await user.click(save());

  expect(await nameAtTop("Koval and Levi")).toBeDefined();
  expect(screen.getByText("Saved")).toBeDefined();
  expect(trees).toEqual([{ ...koval, version: 2, name: "Koval and Levi", secondLanguage: "he" }]);

  // The list does not show the old name.
  await user.click(screen.getByRole("link", { name: "Nothlir" }));
  expect(screen.queryByText("Koval")).toBeNull();
  expect(await screen.findByRole("link", { name: "Koval and Levi" })).toBeDefined();
});

test("MAP-009: after a newer change, the page shows the newer values and keeps what the user typed", async () => {
  const user = userEvent.setup();
  trees = [koval];
  open(`/trees/${koval.id}/settings`);
  await type(user, "My name");
  const newer = replaceTree({ ...koval, version: 2, name: "Newer name", mainLanguage: "pl" });

  await user.click(save());

  const alert = await screen.findByRole("alert");
  expect(within(alert).getByText("Newer name")).toBeDefined();
  expect(within(alert).getByText("Polish")).toBeDefined();
  expect((await nameField()).value).toBe("My name");
  expect(trees).toEqual([newer]);
  // The user did not touch the language, so the next save must not bring the old one back.
  expect(languageButton("Main language").textContent).toBe("Polish");

  await user.click(save());

  expect(await screen.findByText("Saved")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
  expect(trees).toEqual([{ ...newer, version: 3, name: "My name" }]);
});

test("MAP-009: the user can take the newer values", async () => {
  const user = userEvent.setup();
  trees = [koval];
  open(`/trees/${koval.id}/settings`);
  await type(user, "My name");
  replaceTree({ ...koval, version: 2, name: "Newer name" });
  await user.click(save());

  await user.click(await screen.findByRole("button", { name: "Use the newer values" }));

  expect((await nameField()).value).toBe("Newer name");
  expect(screen.queryByRole("alert")).toBeNull();
});

test("MAP-009: when the page reads a newer tree while the user types, the next save is still refused", async () => {
  const user = userEvent.setup();
  trees = [koval];
  open(`/trees/${koval.id}/settings`);
  await type(user, "My name");
  replaceTree({ ...koval, version: 2, name: "Newer name" });

  act(() => {
    window.dispatchEvent(new Event("visibilitychange"));
  });
  await nameAtTop("Newer name");
  expect((await nameField()).value).toBe("My name");
  await user.click(save());

  expect(within(await screen.findByRole("alert")).getByText("Newer name")).toBeDefined();
  expect(trees[0]).toMatchObject({ version: 2, name: "Newer name" });
});

test.each([
  ["/trees/new", "Create a tree"],
  [`/trees/${koval.id}/settings`, "Save"],
])("when the server can't be reached, %s says so and keeps what the user typed", async (path, button) => {
  const user = userEvent.setup();
  trees = [koval];
  open(path);
  await type(user, "My name");
  await chooseLanguage(user, "Main language", "Polish");
  instead = noConnection;

  await user.click(screen.getByRole("button", { name: button }));

  expect((await screen.findByRole("alert")).textContent).toBe(
    "The server does not answer. What you typed is still here.",
  );
  expect((await nameField()).value).toBe("My name");
  expect(languageButton("Main language").textContent).toBe("Polish");

  instead = undefined;
  await user.click(screen.getByRole("button", { name: button }));

  expect(await nameAtTop("My name")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
});

test("a browser without a network also says that the server does not answer", async () => {
  vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
  window.dispatchEvent(new Event("offline"));
  instead = noConnection;
  const user = userEvent.setup();
  open("/trees/new");
  await type(user, "My name");

  await user.click(screen.getByRole("button", { name: "Create a tree" }));

  expect(await screen.findByRole("alert")).toBeDefined();
  vi.restoreAllMocks();
  window.dispatchEvent(new Event("online"));
});

const serverFails = () => Promise.resolve(Response.json({ code: "internal_error" }, { status: 500 }));

test.each([
  ["/", "has no connection", noConnection],
  [`/trees/${koval.id}`, "has no connection", noConnection],
  [`/trees/${koval.id}/settings`, "has no connection", noConnection],
  ["/", "fails", serverFails],
  [`/trees/${koval.id}`, "fails", serverFails],
])(
  "when %s can't read because the server %s, it says so and can try again",
  async (path, _case, answer) => {
    const user = userEvent.setup();
    trees = [koval];
    instead = answer;
    open(path);

    expect((await screen.findByRole("alert")).textContent).toContain("The page could not read this from the server.");
    instead = undefined;
    await user.click(screen.getByRole("button", { name: "Try again" }));

    expect((await screen.findAllByText("Koval")).length).toBeGreaterThan(0);
    expect(screen.queryByRole("alert")).toBeNull();
  },
);

test.each([
  ["an empty name", "   ", "English", "Write a name for the tree."],
  ["two equal languages", "Koval", "Ukrainian", "Choose two different languages, or no second language."],
])("the form explains why the server refuses %s", async (_case, name, second, text) => {
  const user = userEvent.setup();
  open("/trees/new");
  await type(user, name);
  await chooseLanguage(user, "Second language", second);

  await user.click(screen.getByRole("button", { name: "Create a tree" }));

  expect((await screen.findByRole("alert")).textContent).toBe(text);
  expect(trees).toEqual([]);
});

test.each([
  ["0199a000-0000-7000-8000-00000000000f", { code: "not_found" }, 404],
  ["something", { code: "bad_request" }, 400],
])("the address of the unknown tree %s shows that there is no such page", async (id, body, status) => {
  instead = () => Promise.resolve(Response.json(body, { status }));
  open(`/trees/${id}`);

  expect(await screen.findByRole("heading", { level: 1, name: "Page not found" })).toBeDefined();
});

test("a second press while the server works does not create a second tree", async () => {
  const user = userEvent.setup();
  let answer: (response: Response) => void = () => undefined;
  let requests = 0;
  open("/trees/new");
  await type(user, "Koval");
  instead = () => {
    requests++;
    return new Promise((resolve) => (answer = resolve));
  };

  await user.type(await nameField(), "{Enter}");
  await user.type(await nameField(), "{Enter}");

  expect(requests).toBe(1);
  trees = [koval];
  instead = undefined;
  answer(Response.json(koval, { status: 201 }));
  expect(await screen.findByRole("heading", { level: 1, name: "Koval" })).toBeDefined();
});

test("what the user types while the server saves is not lost", async () => {
  const user = userEvent.setup();
  trees = [koval];
  let answer: (response: Response) => void = () => undefined;
  open(`/trees/${koval.id}/settings`);
  await type(user, "First");
  instead = (request) =>
    request.method === "PUT" ? new Promise((resolve) => (answer = resolve)) : undefined;
  await user.click(save());
  await type(user, "Second");

  const saved = replaceTree({ ...koval, version: 2, name: "First" });
  instead = undefined;
  answer(Response.json(saved));

  await nameAtTop("First");
  expect((await nameField()).value).toBe("Second");
  await user.click(save());
  await nameAtTop("Second");
  expect(trees[0]).toMatchObject({ version: 3, name: "Second" });
});
