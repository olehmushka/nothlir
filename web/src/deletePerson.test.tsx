import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import { type UserEvent, userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";

type Schemas = components["schemas"];

const treePath = "/trees/koval";
const api = `/api${treePath}`;

/** The people in the order in which they were added. The first one is the first person of the tree. */
let people: string[];
/** The links of the family in ONT-027. */
let parentages: Schemas["Parentage"][];
let unions: Schemas["Union"][];
let paths: Schemas["PathsAfterDeletion"];
/** Who has no name and no sex any more. */
let nameless: string[];
/** The versions of the names, which another window can change. */
let nameVersion: number;
/** What the page sent, without the questions. */
let sent: { method: string; path: string; body?: unknown }[];
/** A test can hold back or replace an answer here. */
let instead: ((path: string, method: string) => Promise<Response> | undefined) | undefined;

const nameForm = (id: string): Schemas["NameForm"] => ({
  language: "en",
  script: "Latn",
  original: true,
  givenName: id,
  fullName: id,
});
const listed = (id: string): Schemas["ListedPerson"] => ({
  id,
  ...(!nameless.includes(id) && { name: nameForm(id) }),
});
const personOf = (id: string): Schemas["Person"] =>
  nameless.includes(id)
    ? { id, version: 2, names: [] }
    : {
        id,
        version: 1,
        names: [{ id: `name of ${id}`, status: "open", version: nameVersion, type: "birth", forms: [nameForm(id)] }],
        mainNameId: `name of ${id}`,
        sex: { id: `sex of ${id}`, status: "open", version: 1, value: "male" },
      };
const parentage = (childId: string, parentId: string, kind: Schemas["ParentageKind"] = "birth"): Schemas["Parentage"] => ({
  id: `${parentId}-${childId}-${kind}`,
  status: "open",
  version: 1,
  kind,
  childId,
  parentId,
});
const union = (one: string, other: string): Schemas["Union"] => ({ id: `${one}-${other}`, partnerIds: [one, other] });

function linksOf(id: string): Schemas["Links"] {
  const own = {
    parentages: parentages.filter(({ childId, parentId }) => childId === id || parentId === id),
    unions: unions.filter(({ partnerIds }) => partnerIds.includes(id)),
  };
  const ends = [
    ...own.parentages.flatMap(({ childId, parentId }) => [childId, parentId]),
    ...own.unions.flatMap(({ partnerIds }) => partnerIds),
  ];
  return { ...own, people: [...new Set(ends)].filter((end) => end !== id).map(listed) };
}

/** Everyone who can be reached from the person in the middle. The generations do not matter here. */
function viewAround(id: string): Schemas["TreeView"] {
  const reached = new Set([id]);
  for (const one of reached) for (const { id: other } of linksOf(one).people) reached.add(other);
  return {
    people: [...reached].map((one) => ({ ...listed(one), generation: 0, hiddenRelatives: [] })),
    parentages: [],
    unions: [],
  };
}

async function serve(request: Request): Promise<Response> {
  const { pathname, search, searchParams } = new URL(request.url);
  if (request.method !== "GET") {
    const body = request.method === "DELETE" ? undefined : ((await request.clone().json()) as unknown);
    sent.push({ method: request.method, path: pathname + search, body });
  }
  const special = instead?.(pathname, request.method);
  if (special !== undefined) return special;
  if (pathname === "/api/health") return Response.json({ status: "ok" });
  if (pathname === api) return Response.json({ id: "koval", version: 1, name: "Koval", mainLanguage: "en" });
  if (pathname === `${api}/first-person`) {
    const [personId] = people;
    return Response.json(personId === undefined ? {} : { firstPerson: { version: 1, personId } });
  }
  const [id = "", part] = pathname.slice(`${api}/people/`.length).split("/");
  if (!people.includes(id)) return Response.json({ code: "not_found" }, { status: 404 });
  if (request.method === "DELETE") {
    const links = linksOf(id);
    const current = [...links.parentages, ...links.unions].map((link) => link.id);
    if (current.sort().join() !== searchParams.getAll("linkIds").sort().join()) {
      return Response.json({ code: "links_changed", links }, { status: 409 });
    }
    people = people.filter((one) => one !== id);
    parentages = parentages.filter((link) => !links.parentages.includes(link));
    unions = unions.filter((link) => !links.unions.includes(link));
    return new Response(null, { status: 204 });
  }
  if (part === "names-and-sex") {
    const seen = (await request.json()) as Schemas["SeenNamesAndSex"];
    if (seen.names[0]?.version !== nameVersion) {
      return Response.json({ code: "person_changed", person: personOf(id) }, { status: 409 });
    }
    nameless.push(id);
  }
  if (part === "links") return Response.json(linksOf(id));
  if (part === "paths") return Response.json({ afterDeletion: paths });
  if (part === "tree-view") return Response.json(viewAround(id));
  if (part === "relatives") {
    return Response.json({ people: [], parents: [], partners: [], children: [], siblings: [] });
  }
  return Response.json(personOf(id));
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  people = ["Ann", "Alice", "Bob", "Chen", "Kevin", "Elizabeth", "Antony", "Nicole", "David"];
  parentages = [
    parentage("Chen", "Alice"),
    parentage("Chen", "Bob"),
    parentage("Ann", "Alice"),
    parentage("Ann", "Bob"),
    parentage("Antony", "Kevin"),
    parentage("Antony", "Elizabeth"),
    parentage("Nicole", "Kevin"),
    parentage("Nicole", "Elizabeth"),
  ];
  unions = [
    union("Alice", "Bob"),
    union("Kevin", "Elizabeth"),
    union("Chen", "Nicole"),
    union("Ann", "Antony"),
    union("Ann", "David"),
  ];
  paths = "kept";
  nameless = [];
  nameVersion = 1;
  sent = [];
  instead = undefined;
  vi.stubGlobal("fetch", serve);
  vi.stubGlobal("matchMedia", () => ({ matches: true }));
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const keepText = "Remove only the names and facts";
const question = () => screen.getByRole("alertdialog");
const answer = (name: string) => within(question()).findByRole("button", { name });
const links = () =>
  within(question())
    .getAllByRole("listitem")
    .map(({ textContent }) => textContent);
const isGone = () =>
  waitFor(() => {
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(screen.queryByRole("complementary")).toBeNull();
  });

/** Opens the panel of a person, and the question before the deletion. */
async function ask(user: UserEvent, chosen: string, around?: string) {
  const middle = around === undefined ? "" : `around=${around}&`;
  window.history.replaceState(null, "", `${treePath}?${middle}person=${chosen}`);
  render(<App />);
  await user.click(await screen.findByRole("button", { name: "Delete this person" }));
}

test("GEN-017: the question names Ann, Kevin and Elizabeth with their links, and says that they stay", async () => {
  const user = userEvent.setup();
  await ask(user, "Antony");
  await answer("Delete");

  expect(within(question()).getByRole("heading").textContent).toContain("Antony");
  expect(links()).toEqual(["Parent: Kevin", "Parent: Elizabeth", "Partner: Ann"]);
  expect(question().textContent).toContain("All of these people stay in the tree.");
  expect(within(question()).queryByRole("button", { name: keepText })).toBeNull();
  expect(document.activeElement).toBe(within(question()).getByRole("button", { name: "Cancel" }));
  await user.click(await answer("Cancel"));
  expect(sent).toEqual([]);
});

test("GEN-017: two links to the same person are both in the question, with their kinds", async () => {
  parentages.push(parentage("Antony", "Kevin", "genetic"));
  const user = userEvent.setup();
  await ask(user, "Antony");
  await answer("Delete");

  expect(links()).toEqual(["Parent: Kevin", "Parent: Elizabeth", "Parent: Kevin Genetic link", "Partner: Ann"]);
});

test("GEN-017: a person without links is deleted too", async () => {
  people.push("Maya");
  const user = userEvent.setup();
  await ask(user, "Maya");
  await answer("Delete");
  expect(question().textContent).toContain("This person has no links to other people.");
  await user.click(await answer("Delete"));

  await isGone();
  expect(sent).toEqual([{ method: "DELETE", path: `${api}/people/Maya`, body: undefined }]);
  expect(document.activeElement?.id).toBe("card-Ann");
});

test("GEN-017: after the deletion, the tree has no such person, and the focus is on a card", async () => {
  const user = userEvent.setup();
  await ask(user, "Antony");
  await user.click(await answer("Delete"));

  await isGone();
  expect(people).toHaveLength(8);
  expect(sent).toHaveLength(1);
  expect(document.getElementById("card-Antony")).toBeNull();
  expect(document.activeElement?.className).toContain("person-card");
  expect(new URLSearchParams(window.location.search).has("around")).toBe(false);
});

test.each([
  ["the address", "Antony", "Antony"],
  ["the server", "Ann", undefined],
])("after the person in the middle from %s is deleted, a relative is in the middle", async (_, chosen, around) => {
  const user = userEvent.setup();
  const relative = linksOf(chosen).parentages[0]?.parentId ?? "";
  await ask(user, chosen, around);
  await user.click(await answer("Delete"));

  await isGone();
  expect(new URLSearchParams(window.location.search).get("around")).toBe(relative);
  expect(document.activeElement?.id).toBe(`card-${relative}`);
  expect(screen.queryByText("This person is not in the tree.")).toBeNull();
});

test("KIN-026: when the person in the middle had no links, the tree is around the first person", async () => {
  people = ["Maya", "Ann"];
  const user = userEvent.setup();
  await ask(user, "Maya", "Maya");
  await user.click(await answer("Delete"));

  await isGone();
  expect(window.location.search).toBe("");
  expect(document.activeElement?.id).toBe("card-Ann");
});

test("after the last person is deleted, the page offers to add the first one", async () => {
  people = ["Maya"];
  const user = userEvent.setup();
  await ask(user, "Maya");
  await user.click(await answer("Delete"));

  await isGone();
  expect(await screen.findByText("There are no people in this tree yet.")).toBeDefined();
});

test.each([
  ["lost", "some of the others are no longer connected"],
  ["not_known", "some of the others may no longer be connected"],
] as const)("GEN-025: when the paths are %s, the person can stay without a name", async (value, text) => {
  paths = value;
  const user = userEvent.setup();
  await ask(user, "Chen");
  await answer("Delete");

  expect(question().textContent).toContain(text);
  const buttons = within(question()).getAllByRole("button");
  expect(buttons.map(({ textContent }) => textContent)).toEqual([keepText, "Delete", "Cancel"]);
  await user.click(await answer(keepText));
  await waitFor(() => {
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });
  const panel = screen.getByRole("complementary");
  expect(within(panel).getByRole("heading", { level: 2 }).textContent).toBe("Name unknown");
  await waitFor(() => {
    expect(document.getElementById("card-Chen")?.textContent).toContain("Name unknown");
  });
  expect(people).toContain("Chen");
  expect(sent).toEqual([
    {
      method: "POST",
      path: `${api}/people/Chen/names-and-sex/removal`,
      body: { names: [{ id: "name of Chen", version: 1 }], sex: { id: "sex of Chen", version: 1 } },
    },
  ]);
});

test("GEN-025: a person who has no name and no sex gets no offer to remove them", async () => {
  paths = "lost";
  nameless = ["Chen"];
  const user = userEvent.setup();
  await ask(user, "Chen");
  await answer("Delete");

  expect(question().textContent).toContain("no longer connected");
  expect(within(question()).queryByRole("button", { name: keepText })).toBeNull();
});

test("GEN-025: nobody can be deleted before the server says if a path is lost", async () => {
  let give: (response: Response) => void = () => undefined;
  instead = (path) => (path.endsWith("/paths") ? new Promise((resolve) => (give = resolve)) : undefined);
  const user = userEvent.setup();
  await ask(user, "Chen");
  await waitFor(() => {
    expect(links()).toHaveLength(3);
  });
  expect(within(question()).queryByRole("button", { name: "Delete" })).toBeNull();
  give(Response.json({ afterDeletion: "lost" }));

  expect(await answer(keepText)).toBeDefined();
  expect(await answer("Delete")).toBeDefined();
});

test("MAP-009: when the links changed in another window, the question shows the current ones and asks again", async () => {
  const user = userEvent.setup();
  await ask(user, "Antony");
  await answer("Delete");
  people.push("Maya");
  parentages.push(parentage("Maya", "Antony", "adoptive"));
  paths = "lost";
  await user.click(await answer("Delete"));

  expect((await within(question()).findByRole("alert")).textContent).toContain("nobody was deleted");
  expect(links()).toContain("Child: Maya Adoptive link");
  expect(question().contains(document.activeElement)).toBe(true);
  expect(people).toContain("Antony");
  // The new link can also change the answer about the paths.
  expect(await answer(keepText)).toBeDefined();
  await user.click(await answer("Delete"));
  await isGone();
  expect(people).not.toContain("Antony");
  expect(people).toContain("Maya");
});

test("MAP-009: names that changed in another window are shown before they are removed", async () => {
  paths = "lost";
  const user = userEvent.setup();
  await ask(user, "Chen");
  await answer(keepText);
  nameVersion = 2;
  await user.click(await answer(keepText));

  const alert = await within(question()).findByRole("alert");
  expect(alert.textContent).toContain("nothing was removed");
  expect(alert.textContent).toContain("Chen");
  expect(nameless).toEqual([]);
  await user.click(await answer(keepText));
  await waitFor(() => {
    expect(nameless).toEqual(["Chen"]);
  });
});

test("without a connection, the question stays and says so", async () => {
  instead = (_, method) => (method === "DELETE" ? Promise.reject(new TypeError("Failed to fetch")) : undefined);
  const user = userEvent.setup();
  await ask(user, "Antony");
  await user.click(await answer("Delete"));

  expect((await within(question()).findByRole("alert")).textContent).toBe("The server does not answer. Try again.");
  instead = undefined;
  await user.click(await answer("Delete"));
  await isGone();
});

test("when the links can't be read, nothing can be deleted, and the user can try again", async () => {
  instead = (path) => (path.endsWith("/links") ? Promise.reject(new TypeError("Failed to fetch")) : undefined);
  const user = userEvent.setup();
  await ask(user, "Antony");
  const again = await answer("Try again");
  expect(within(question()).queryByRole("button", { name: "Delete" })).toBeNull();
  instead = undefined;
  await user.click(again);

  expect(await answer("Delete")).toBeDefined();
});

test("MAP-003: a person whom another window deleted gets a text", async () => {
  const user = userEvent.setup();
  await ask(user, "Antony");
  await user.click(await answer("Cancel"));
  people = people.filter((id) => id !== "Antony");
  await user.click(screen.getByRole("button", { name: "Delete this person" }));

  expect((await within(question()).findByRole("alert")).textContent).toContain("does not exist any more");
  expect(within(question()).queryByRole("button", { name: "Delete" })).toBeNull();
});
