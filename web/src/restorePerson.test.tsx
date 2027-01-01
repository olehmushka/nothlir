import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { type UserEvent, userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";

type Schemas = components["schemas"];

const treePath = "/trees/koval";
const api = `/api${treePath}`;
const deletedPath = `${treePath}/people/deleted`;

/** Everyone who was ever in the tree. The first one who is not deleted is the first person of the tree. */
let everyone: string[];
/** The deleted people with the time of the deletion. The newest deletion is the first one. */
let deleted: Map<string, string>;
/** The links stay when a person is deleted (D0012). */
let parentages: Schemas["Parentage"][];
let unions: Schemas["Union"][];
/** The links that break a rule when someone is restored. */
let lostLinks: Schemas["LostLink"][];
/** How many deleted people are in one part of the list. */
let partSize: number;
/** Who was restored, in this order. */
let restored: string[];
/** A test can hold back or replace an answer here. */
let instead: ((path: string, method: string) => Promise<Response> | undefined) | undefined;

const nameForm = (id: string): Schemas["NameForm"] => ({
  language: "en",
  script: "Latn",
  original: true,
  givenName: id,
  fullName: id,
});
const listed = (id: string): Schemas["ListedPerson"] => ({ id, name: nameForm(id) });
const personOf = (id: string): Schemas["Person"] => ({
  id,
  version: 1,
  names: [{ id: `name of ${id}`, status: "open", version: 1, type: "birth", forms: [nameForm(id)] }],
  mainNameId: `name of ${id}`,
});
const parentage = (childId: string, parentId: string, kind: Schemas["ParentageKind"] = "birth"): Schemas["Parentage"] => ({
  id: `${parentId}-${childId}-${kind}`,
  status: "open",
  version: 1,
  kind,
  childId,
  parentId,
});
const union = (one: string, other: string): Schemas["Union"] => ({ id: `${one}-${other}`, partnerIds: [one, other] });
const isHere = (id: string) => everyone.includes(id) && !deleted.has(id);

function linksOf(id: string): Schemas["Links"] {
  const own = {
    parentages: parentages.filter(({ childId, parentId }) => [childId, parentId].includes(id)),
    unions: unions.filter(({ partnerIds }) => partnerIds.includes(id)),
  };
  const shown = {
    parentages: own.parentages.filter(({ childId, parentId }) => isHere(childId) && isHere(parentId)),
    unions: own.unions.filter(({ partnerIds }) => partnerIds.every(isHere)),
  };
  const ends = [
    ...shown.parentages.flatMap(({ childId, parentId }) => [childId, parentId]),
    ...shown.unions.flatMap(({ partnerIds }) => partnerIds),
  ];
  return { ...shown, people: [...new Set(ends)].filter((end) => end !== id).map(listed) };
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

function relativesOf(id: string): Schemas["Relatives"] {
  const links = linksOf(id);
  return {
    people: links.people,
    parents: links.parentages
      .filter(({ childId }) => childId === id)
      .map((link) => ({ personId: link.parentId, parentages: [link] })),
    partners: links.unions.map((link) => ({
      personId: link.partnerIds.find((one) => one !== id) ?? "",
      union: link,
    })),
    children: [],
    siblings: [],
  };
}

const notFound = () => Response.json({ code: "not_found" }, { status: 404 });

function serve(request: Request): Promise<Response> {
  const { pathname, searchParams } = new URL(request.url);
  return instead?.(pathname, request.method) ?? Promise.resolve(answerTo(request.method, pathname, searchParams));
}

function answerTo(method: string, pathname: string, search: URLSearchParams): Response {
  if (pathname === "/api/health") return Response.json({ status: "ok" });
  if (pathname === api) return Response.json({ id: "koval", version: 1, name: "Koval", mainLanguage: "en" });
  if (pathname === `${api}/first-person`) {
    const personId = everyone.find(isHere);
    return Response.json(personId === undefined ? {} : { firstPerson: { version: 1, personId } });
  }
  if (pathname === `${api}/people`) return Response.json({ people: everyone.filter(isHere).map(listed) });
  if (pathname === `${api}/deleted-people`) {
    const start = Number(search.get("after") ?? 0);
    const all = [...deleted].map(([id, deletedAt]) => ({ person: listed(id), deletedAt }));
    const end = start + partSize;
    return Response.json({ people: all.slice(start, end), ...(end < all.length && { next: String(end) }) });
  }
  const [list, id = "", part] = pathname.slice(api.length + 1).split("/");
  if (list === "deleted-people") {
    if (!deleted.delete(id)) return notFound();
    restored.push(id);
    return Response.json({ person: personOf(id), lostLinks });
  }
  if (!isHere(id)) return notFound();
  if (method === "DELETE") {
    deleted = new Map([[id, "2026-12-31T12:00:00Z"], ...deleted]);
    return new Response(null, { status: 204 });
  }
  if (part === "links") return Response.json(linksOf(id));
  if (part === "paths") return Response.json({ afterDeletion: "kept" });
  if (part === "tree-view") return Response.json(viewAround(id));
  if (part === "relatives") return Response.json(relativesOf(id));
  return Response.json(personOf(id));
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  everyone = ["Ann", "Kevin", "Elizabeth", "Antony"];
  deleted = new Map();
  parentages = [parentage("Antony", "Kevin"), parentage("Antony", "Elizabeth")];
  unions = [union("Kevin", "Elizabeth"), union("Ann", "Antony")];
  lostLinks = [];
  partSize = 100;
  restored = [];
  instead = undefined;
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.stubGlobal("fetch", serve);
  vi.stubGlobal("matchMedia", () => ({ matches: true }));
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const setup = () => userEvent.setup({ advanceTimers: (time) => vi.advanceTimersByTime(time) });
const addressPart = (name: string) => new URLSearchParams(window.location.search).get(name);
const restoreButton = () => screen.findByRole("button", { name: "Restore" });
const panelOf = async (name: string) => {
  const panel = await screen.findByRole("complementary");
  await within(panel).findByRole("heading", { level: 2, name });
  return panel;
};
const wait = (milliseconds: number) => act(() => vi.advanceTimersByTimeAsync(milliseconds));

function open(address: string) {
  window.history.replaceState(null, "", address);
  render(<App />);
}

/** Deletes a person from the panel, and waits for the message. */
async function remove(user: UserEvent, chosen: string) {
  open(`${treePath}?person=${chosen}`);
  await user.click(await screen.findByRole("button", { name: "Delete this person" }));
  await user.click(await within(await screen.findByRole("alertdialog")).findByRole("button", { name: "Delete" }));
  return restoreButton();
}

test("GEN-026: after Antony is deleted, one press brings him back with his union and his parents", async () => {
  const user = setup();
  const button = await remove(user, "Antony");
  expect(screen.getByText(/^Deleted:/).textContent).toBe("Deleted: Antony");
  expect(document.getElementById("card-Antony")).toBeNull();
  await user.click(button);

  const panel = await panelOf("Antony");
  expect(restored).toEqual(["Antony"]);
  for (const name of ["Ann", "Kevin", "Elizabeth"]) {
    expect(await within(panel).findByRole("button", { name: new RegExp(`^${name}`) })).toBeDefined();
    expect(document.getElementById(`card-${name}`)).not.toBeNull();
  }
  expect(document.getElementById("card-Antony")).not.toBeNull();
  expect(screen.queryByRole("button", { name: "Restore" })).toBeNull();
  // Antony is near the person in the middle, so the tree does not move to him.
  expect(addressPart("around")).toBeNull();
  await waitFor(() => {
    expect(document.activeElement).toBe(panel);
  });
});

test("GEN-026: the only person of a tree can be restored at once", async () => {
  everyone = ["Maya"];
  const user = setup();
  const button = await remove(user, "Maya");
  expect(await screen.findByText("There are no people in this tree yet.")).toBeDefined();
  await user.click(button);

  await panelOf("Maya");
  expect(addressPart("around")).toBe("Maya");
  expect(document.getElementById("card-Maya")).not.toBeNull();
});

test("the message goes away after some seconds", async () => {
  await remove(setup(), "Antony");
  await wait(5_000);
  expect(screen.queryByRole("button", { name: "Restore" })).not.toBeNull();
  await wait(6_000);
  expect(screen.queryByRole("button", { name: "Restore" })).toBeNull();
});

test("the message stays while the mouse is on it", async () => {
  const user = setup();
  const button = await remove(user, "Antony");
  await user.hover(button);
  await wait(60_000);
  expect(button.isConnected).toBe(true);
  await user.unhover(button);
  await wait(11_000);
  expect(button.isConnected).toBe(false);
});

test("the message stays while it has the focus, also when the user looks at another window", async () => {
  const button = await remove(setup(), "Antony");
  act(() => {
    button.focus();
  });
  // When the window loses the focus, the browser sends this event, but the button is still the active element.
  fireEvent.blur(button);
  await wait(60_000);
  expect(button.isConnected).toBe(true);
  act(() => {
    button.blur();
  });
  await wait(11_000);
  expect(button.isConnected).toBe(false);
});

test("without a connection, the message stays and says so", async () => {
  const user = setup();
  const button = await remove(user, "Antony");
  instead = (path) => (path.endsWith("/restoration") ? Promise.reject(new TypeError("Failed to fetch")) : undefined);
  await user.click(button);
  expect((await screen.findByRole("alert")).textContent).toBe("The server does not answer. Try again.");
  instead = undefined;
  await user.click(await restoreButton());

  await panelOf("Antony");
});

test("GEN-026: after the message, the page names the link that did not come back, until the user closes it", async () => {
  lostLinks = [{ parentage: parentage("Antony", "Kevin", "genetic"), person: listed("Kevin"), reason: "third_genetic_parent" }];
  const user = setup();
  await user.click(await remove(user, "Antony"));

  const alert = await screen.findByRole("alert");
  expect(alert.textContent).toContain("Restored: Antony");
  expect(within(alert).getByRole("listitem").textContent).toBe(
    "Parent: Kevin Genetic link A person can have only two genetic parents.",
  );
  await wait(60_000);
  expect(alert.isConnected).toBe(true);
  await user.click(within(alert).getByRole("button", { name: "Close" }));
  expect(screen.queryByRole("alert")).toBeNull();
  expect(document.activeElement).toBe(screen.getByRole("complementary"));
});

test("GEN-026: the tab People leads to the list of deleted people, and restoring opens the tree around the person", async () => {
  deleted = new Map([
    ["Antony", "2026-12-31T12:00:00Z"],
    ["Kevin", "2026-12-01T12:00:00Z"],
  ]);
  const user = setup();
  open(`${treePath}/people`);
  await user.click(await screen.findByRole("link", { name: "Deleted people" }));

  const rows = await screen.findAllByRole("listitem");
  expect(rows.map(({ textContent }) => textContent)).toEqual([
    "Antony Deleted: December 31, 2026Restore",
    "Kevin Deleted: December 1, 2026Restore",
  ]);
  await user.click(screen.getByRole("button", { name: "Restore Antony" }));
  await panelOf("Antony");
  expect(window.location.pathname).toBe(treePath);
  expect(addressPart("around")).toBe("Antony");
  expect(restored).toEqual(["Antony"]);
  expect(screen.queryByRole("alert")).toBeNull();
});

test("GEN-026: a list with more than one part shows everyone", async () => {
  partSize = 2;
  deleted = new Map(["Antony", "Kevin", "Elizabeth"].map((id) => [id, "2026-12-31T12:00:00Z"]));
  const user = setup();
  open(deletedPath);
  await user.click(await screen.findByRole("button", { name: "Show more" }));

  await waitFor(() => {
    expect(screen.getAllByRole("listitem")).toHaveLength(3);
  });
  expect(screen.queryByRole("button", { name: "Show more" })).toBeNull();
});

test.each([
  ["en", "Nobody is deleted."],
  ["uk", "Видалених людей немає."],
  ["he", "אין אנשים שנמחקו."],
])("the list says in %s that nobody is deleted", async (language, text) => {
  localStorage.setItem("nothlir.language", language);
  open(deletedPath);
  expect(await screen.findByText(text)).toBeDefined();
  expect(screen.queryByRole("list")).toBeNull();
});

test.each([
  ["en", "December 31, 2026"],
  ["uk", "31 грудня 2026"],
  ["he", "31 בדצמבר 2026"],
])("MAP-011: the day of the deletion is in the format of %s", async (language, day) => {
  localStorage.setItem("nothlir.language", language);
  deleted = new Map([["Antony", "2026-12-31T12:00:00Z"]]);
  open(deletedPath);
  expect((await screen.findByRole("listitem")).textContent).toContain(day);
});

const reasons = {
  en: {
    parentage_exists: "These two people already have a link of this kind.",
    own_ancestor: "With this link, someone would be their own ancestor.",
    third_birth_parent: "A person can have only two birth parents.",
    third_genetic_parent: "A person can have only two genetic parents.",
    second_birth_mother: "A person can have only one birth mother.",
    second_birth_father: "A person can have only one birth father.",
  },
  uk: {
    parentage_exists: "Ці двоє людей уже мають зв’язок такого виду.",
    own_ancestor: "Із цим зв’язком хтось став би власним предком.",
    third_birth_parent: "Людина може мати лише двох батьків за народженням.",
    third_genetic_parent: "Людина може мати лише двох генетичних батьків.",
    second_birth_mother: "Людина може мати лише одну матір за народженням.",
    second_birth_father: "Людина може мати лише одного батька за народженням.",
  },
  he: {
    parentage_exists: "לשני האנשים האלה כבר יש קשר מהסוג הזה.",
    own_ancestor: "בקשר הזה מישהו יהיה אב קדמון של עצמו.",
    third_birth_parent: "לאדם יכולים להיות רק שני הורים מלידה.",
    third_genetic_parent: "לאדם יכולים להיות רק שני הורים גנטיים.",
    second_birth_mother: "לאדם יכולה להיות רק אם אחת מלידה.",
    second_birth_father: "לאדם יכול להיות רק אב אחד מלידה.",
  },
} as const;

test.each(["en", "uk", "he"] as const)(
  "GEN-026, MAP-011: each link that did not come back has the other person and the reason in %s",
  async (language) => {
    localStorage.setItem("nothlir.language", language);
    deleted = new Map([["Antony", "2026-12-31T12:00:00Z"]]);
    const texts = Object.entries(reasons[language]) as [Schemas["ErrorCode"], string][];
    lostLinks = texts.map(([reason], index) => ({
      parentage: { ...parentage(`Child ${String(index)}`, "Antony"), id: reason },
      person: listed(`Child ${String(index)}`),
      reason,
    }));
    const user = setup();
    open(deletedPath);
    await user.click(within(await screen.findByRole("listitem")).getByRole("button"));

    const alert = await screen.findByRole("alert");
    const shown = within(alert)
      .getAllByRole("listitem")
      .map(({ textContent }) => textContent);
    expect(shown).toHaveLength(6);
    texts.forEach(([, text], index) => {
      expect(shown[index]).toContain(`Child ${String(index)}`);
      expect(shown[index]?.endsWith(text)).toBe(true);
    });
  },
);

test("MAP-009: when another window restored the person first, the list says so and is read again", async () => {
  deleted = new Map([["Antony", "2026-12-31T12:00:00Z"]]);
  const user = setup();
  open(deletedPath);
  const button = await screen.findByRole("button", { name: "Restore Antony" });
  deleted.clear();
  await user.click(button);

  expect((await screen.findByRole("alert")).textContent).toBe("This person is not in the list of deleted people any more.");
  expect(await screen.findByText("Nobody is deleted.")).toBeDefined();
  expect(window.location.pathname).toBe(deletedPath);
});

test("when the list can't be read, the user can try again", async () => {
  instead = (path) => (path.endsWith("/deleted-people") ? Promise.reject(new TypeError("Failed to fetch")) : undefined);
  const user = setup();
  open(deletedPath);
  const again = await screen.findByRole("button", { name: "Try again" });
  instead = undefined;
  await user.click(again);
  expect(await screen.findByText("Nobody is deleted.")).toBeDefined();
});
