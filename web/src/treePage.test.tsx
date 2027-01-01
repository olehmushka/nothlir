import { act, cleanup, render, screen, within } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";

type Tree = components["schemas"]["Tree"];
type ViewedPerson = components["schemas"]["ViewedPerson"];

const koval: Tree = {
  id: "0199a000-0000-7000-8000-000000000001",
  version: 1,
  name: "Koval",
  mainLanguage: "uk",
  secondLanguage: "en",
};
const treePath = `/trees/${koval.id}`;

const olena = viewed(1, "Олена Коваль", "Olena Koval");
const taras = viewed(2, "Тарас Шевчук", "Taras Shevchuk");

// A small server. The first person is the one who was added first.
let people: ViewedPerson[];
// A test can put its own answer here.
let instead: ((path: string) => Promise<Response> | undefined) | undefined;

function serve(request: Request): Promise<Response> {
  return instead?.(new URL(request.url).pathname) ?? Promise.resolve(answer(request));
}

function answer(request: Request): Response {
  const path = new URL(request.url).pathname;
  const [first] = people;
  if (path === "/api/health") {
    return Response.json({ status: "ok" });
  }
  if (path === `/api${treePath}`) {
    return Response.json(koval);
  }
  if (path === `/api${treePath}/first-person`) {
    return Response.json(first === undefined ? {} : { firstPerson: { version: 1, personId: first.id } });
  }
  if (path === `/api${treePath}/people`) {
    if (request.method === "POST") {
      people.push(olena);
      return Response.json({ id: olena.id, version: 1, names: [] }, { status: 201 });
    }
    return Response.json({ people: people.map(({ id, name, secondName }) => ({ id, name, secondName })) });
  }
  const centre = people.find(({ id }) => path === `/api${treePath}/people/${id}/tree-view`);
  return centre
    ? Response.json({ people: [centre], parentages: [], unions: [] })
    : Response.json({ code: "not_found" }, { status: 404 });
}

function viewed(number: number, ukrainian: string, english: string): ViewedPerson {
  return {
    id: `0199a000-0000-7000-8000-${String(number).padStart(12, "0")}`,
    generation: 0,
    name: { language: "uk", script: "Cyrl", original: true, fullName: ukrainian },
    secondName: { language: "en", script: "Latn", original: false, fullName: english },
  };
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  people = [olena, taras];
  instead = undefined;
  vi.stubGlobal("fetch", serve);
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function open(path = treePath) {
  window.history.replaceState(null, "", path);
  return render(<App />);
}

const main = () => within(screen.getByRole("main"));
const inMiddle = (name: string) => main().findByRole("button", { name });

test("KIN-026: a tree opens around its first person, and its name and three tabs are at the top", async () => {
  open();

  expect(await inMiddle("Олена Коваль Olena Koval")).toBeDefined();
  expect(main().queryByText("Тарас Шевчук")).toBeNull();
  const top = within(screen.getByRole("banner"));
  expect(top.getByRole("heading", { level: 1, name: "Koval" })).toBeDefined();
  const tabs = within(top.getByRole("navigation")).getAllByRole("link");
  expect(tabs.map((tab) => [tab.textContent, tab.getAttribute("aria-current")])).toEqual([
    ["Family", "page"],
    ["People", null],
    ["Settings", null],
  ]);
});

test.each([
  ["People", "people", "People"],
  ["Settings", "settings", "Settings"],
])("KIN-026: the tab %s is one press away, and so is the way back", async (tab, path, heading) => {
  const user = userEvent.setup();
  open();
  await inMiddle("Олена Коваль Olena Koval");
  await user.click(screen.getByRole("link", { name: tab }));

  expect(window.location.pathname).toBe(`${treePath}/${path}`);
  expect(await screen.findByRole("heading", { level: 1, name: heading })).toBeDefined();
  expect(screen.getByRole("link", { name: tab }).getAttribute("aria-current")).toBe("page");
  await user.click(screen.getByRole("link", { name: "Family" }));
  expect(await inMiddle("Олена Коваль Olena Koval")).toBeDefined();
});

test("a page that is not about one tree has no tabs", async () => {
  open("/trees/new");

  expect(await screen.findByRole("heading", { level: 1, name: "Create a tree" })).toBeDefined();
  expect(screen.queryByRole("navigation")).toBeNull();
});

test.each([
  ["the tree", treePath],
  ["the list of people", `${treePath}/people`],
])("KIN-026: an empty tree offers the first person on the page of %s, and opens around them", async (_page, path) => {
  const user = userEvent.setup();
  people = [];
  open(path);

  expect(await screen.findByText("There are no people in this tree yet.")).toBeDefined();
  await user.click(screen.getByRole("link", { name: "Add the first person" }));
  const pages = window.history.length;
  await user.click(await screen.findByRole("button", { name: "Add a person" }));

  expect(await inMiddle("Олена Коваль Olena Koval")).toBeDefined();
  expect(window.location.pathname + window.location.search).toBe(`${treePath}?around=${olena.id}`);
  // "Back" does not go to the form again.
  expect(window.history.length).toBe(pages);
  act(() => {
    window.history.back();
  });
  // The page does not remember that the tree was empty.
  await vi.waitFor(() => {
    expect(window.location.search).toBe("");
  });
  expect(screen.queryByText("There are no people in this tree yet.")).toBeNull();
});

test("the address holds the person in the middle, and 'back' returns to the one before", async () => {
  open(`${treePath}?around=${olena.id}`);
  await inMiddle("Олена Коваль Olena Koval");

  act(() => {
    window.history.pushState(null, "", `${treePath}?around=${taras.id}`);
    window.dispatchEvent(new PopStateEvent("popstate"));
  });
  await inMiddle("Тарас Шевчук Taras Shevchuk");
  expect(main().queryByText("Олена Коваль")).toBeNull();
  act(() => {
    window.history.back();
  });

  expect(await inMiddle("Олена Коваль Olena Koval")).toBeDefined();
  expect(main().queryByText("Тарас Шевчук")).toBeNull();
});

test.each([
  ["is not in the tree", "0199a000-0000-7000-8000-00000000000f", { code: "not_found" }, 404],
  ["is not an ID", "something", { code: "bad_request" }, 400],
])("an address with a person who %s says so, and leads to the first person", async (_case, id, body, status) => {
  const user = userEvent.setup();
  instead = (path) => (path.includes(id) ? Promise.resolve(Response.json(body, { status })) : undefined);
  open(`${treePath}?around=${id}`);

  expect(await screen.findByText("This person is not in the tree.")).toBeDefined();
  await user.click(screen.getByRole("link", { name: "Show the tree around the first person" }));

  expect(await inMiddle("Олена Коваль Olena Koval")).toBeDefined();
  expect(window.location.search).toBe("");
});

test.each(["first-person", "tree-view"])("when the page can't read %s, it says so and can try again", async (part) => {
  const user = userEvent.setup();
  instead = (path) => (path.endsWith(part) ? Promise.reject(new TypeError("Failed to fetch")) : undefined);
  open();
  await screen.findByRole("alert");
  instead = undefined;
  await user.click(screen.getByRole("button", { name: "Try again" }));

  expect(await inMiddle("Олена Коваль Olena Koval")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
});

test("a person without a name can be in the middle too", async () => {
  people = [{ id: olena.id, generation: 0 }];
  open();

  expect(await inMiddle("Name unknown")).toBeDefined();
});

test("KIN-027: a press on a card chooses the person and does not move the middle", async () => {
  const user = userEvent.setup();
  open();
  await user.click(await inMiddle("Олена Коваль Olena Koval"));

  expect(window.location.pathname + window.location.search).toBe(`${treePath}?person=${olena.id}`);
});
