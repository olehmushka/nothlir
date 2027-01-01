import { act, cleanup, render, screen, waitFor, within } from "@testing-library/react";
import { type UserEvent, userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";

type Schemas = components["schemas"];
type Parentage = Schemas["Parentage"];
type Union = Schemas["Union"];

const treePath = "/trees/koval";
const people = ["Ann", "Alice", "Bob", "Kevin"];

let parentages: Parentage[];
let unions: Union[];
/** What the page sent, without the questions. */
let sent: { method: string; path: string; body?: unknown }[];
/** A test can replace an answer here. */
let instead: ((path: string, method: string) => Promise<Response> | undefined) | undefined;

const named = (id: string) => ({
  id,
  name: { language: "en", script: "Latn", original: true, givenName: id, fullName: id },
});
const parentage = (childId: string, parentId: string, kind: Parentage["kind"]): Parentage => ({
  id: `${parentId}-${childId}-${kind}`,
  status: "open",
  version: 1,
  kind,
  childId,
  parentId,
});
const union = (one: string, other: string, value?: Schemas["UnionKindValue"]): Union => ({
  id: `${one}-${other}`,
  partnerIds: [one, other],
  ...(value !== undefined && { kind: { id: `kind of ${one}-${other}`, status: "open", version: 1, value } }),
});
const refuse = (code: string) => () => Promise.resolve(Response.json({ code }, { status: 422 }));

function relativesOf(id: string): Schemas["Relatives"] {
  const grouped = (links: Parentage[], end: "childId" | "parentId") =>
    [...new Set(links.map((link) => link[end]))].map((personId) => ({
      personId,
      parentages: links.filter((link) => link[end] === personId),
    }));
  return {
    people: people.map(named),
    parents: grouped(parentages.filter(({ childId }) => childId === id), "parentId"),
    partners: unions
      .filter(({ partnerIds }) => partnerIds.includes(id))
      .map((one) => ({ personId: one.partnerIds.find((partner) => partner !== id) ?? "", union: one })),
    children: grouped(parentages.filter(({ parentId }) => parentId === id), "childId").map((child) => ({
      ...child,
      otherParents: grouped(
        parentages.filter(({ childId, parentId }) => childId === child.personId && parentId !== id),
        "parentId",
      ),
    })),
    siblings: [],
  };
}

async function changeParentage(request: Request, id: string, query: URLSearchParams) {
  const link = parentages.find((one) => one.id === id);
  if (link === undefined) return Response.json({ code: "not_found" }, { status: 404 });
  const change =
    request.method === "DELETE"
      ? { version: Number(query.get("version")), kind: undefined }
      : ((await request.json()) as Schemas["ParentageChange"]);
  if (change.version !== link.version) {
    return Response.json({ code: "parentage_changed", parentage: link }, { status: 409 });
  }
  if (change.kind === undefined) {
    parentages = parentages.filter((one) => one !== link);
    return new Response(null, { status: 204 });
  }
  const changed = { ...link, kind: change.kind, version: link.version + 1 };
  parentages = parentages.map((one) => (one === link ? changed : one));
  return Response.json(changed);
}

async function changeUnion(request: Request, id: string, query: URLSearchParams) {
  const old = unions.find((one) => one.id === id);
  if (old === undefined) return Response.json({ code: "not_found" }, { status: 404 });
  const isDeletion = request.method === "DELETE";
  const change = isDeletion ? {} : ((await request.json()) as Schemas["UnionKindChange"]);
  const seen = isDeletion
    ? { id: query.get("kindId") ?? undefined, version: Number(query.get("kindVersion") ?? 0) }
    : { id: change.seen?.id, version: change.seen?.version ?? 0 };
  if (seen.id !== old.kind?.id || seen.version !== (old.kind?.version ?? 0)) {
    return Response.json({ code: "union_kind_changed", union: old }, { status: 409 });
  }
  if (isDeletion) {
    unions = unions.filter((one) => one !== old);
    return new Response(null, { status: 204 });
  }
  const { kind, ...rest } = old;
  const changed: Union =
    change.value === undefined
      ? rest
      : {
          ...rest,
          kind: { id: `kind of ${id}`, status: "open", version: (kind?.version ?? 0) + 1, value: change.value },
        };
  unions = unions.map((one) => (one === old ? changed : one));
  return Response.json(changed);
}

async function serve(request: Request): Promise<Response> {
  const { pathname, searchParams } = new URL(request.url);
  if (request.method !== "GET") {
    const body = request.method === "DELETE" ? undefined : ((await request.clone().json()) as unknown);
    sent.push({ method: request.method, path: pathname + new URL(request.url).search, body });
  }
  const special = instead?.(pathname, request.method);
  if (special !== undefined) return special;
  if (pathname === "/api/health") return Response.json({ status: "ok" });
  if (pathname === `/api${treePath}`) {
    return Response.json({ id: "koval", version: 1, name: "Koval", mainLanguage: "en" });
  }
  if (pathname === `/api${treePath}/first-person`) {
    return Response.json({ firstPerson: { version: 1, personId: "Ann" } });
  }
  const [collection, id = "", part, link = ""] = pathname.slice(`/api${treePath}/`.length).split("/");
  if (collection === "unions") return changeUnion(request, id, searchParams);
  if (part === "parentages") return changeParentage(request, link, searchParams);
  if (part === "relatives") return Response.json(relativesOf(id));
  if (part === "tree-view") {
    return Response.json({ people: [{ ...named(id), generation: 0, hiddenRelatives: [] }], parentages: [], unions: [] });
  }
  return Response.json({
    id,
    version: 1,
    names: [{ id: `name of ${id}`, status: "open", version: 1, type: "birth", forms: [named(id).name] }],
    mainNameId: `name of ${id}`,
  });
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  parentages = [parentage("Ann", "Alice", "birth"), parentage("Ann", "Bob", "birth")];
  unions = [union("Alice", "Bob"), union("Alice", "Kevin", "marriage")];
  sent = [];
  instead = undefined;
  vi.stubGlobal("fetch", serve);
  vi.stubGlobal("matchMedia", () => ({ matches: true }));
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const panel = () => screen.getByRole("complementary", { name: "Chosen person" });
const button = (name: string) => within(panel()).getByRole("button", { name });
const row = async (group: string, person: string) => {
  const region = await within(panel()).findByRole("region", { name: group });
  const found = within(region)
    .getAllByRole("listitem")
    .find(({ textContent }) => textContent.startsWith(person));
  if (found === undefined) throw new Error(`${person} is not in the group`);
  return found;
};

/** Opens the panel of a person, and the form for the link to a relative. */
async function openLink(user: UserEvent, chosen: string, group: string, relative: string, name = "Change the link") {
  window.history.replaceState(null, "", `${treePath}?person=${chosen}`);
  render(<App />);
  await screen.findByRole("complementary");
  await user.click(within(await row(group, relative)).getByRole("button", { name }));
}

const kindButton = () => within(panel()).getByRole("button", { name: /Kind of link/ });
async function chooseKind(user: UserEvent, kind: string) {
  await user.click(kindButton());
  await user.click(screen.getByRole("option", { name: kind }));
}
const deleteInQuestion = () => within(screen.getByRole("alertdialog")).getByRole("button", { name: "Delete" });

test("ONT-020: a birth link becomes an adoptive one, and the panel shows it before the server is asked again", async () => {
  const user = userEvent.setup();
  await openLink(user, "Ann", "Parents", "Bob");
  expect(within(panel()).getByRole("heading", { level: 3, name: "Parent: Bob" })).toBe(document.activeElement);
  instead = (path, method) =>
    method === "GET" && path.endsWith("/relatives") ? new Promise<Response>(() => undefined) : undefined;
  await chooseKind(user, "Adoptive link");
  await user.click(button("Save"));

  await waitFor(async () => {
    expect((await row("Parents", "Bob")).textContent).toContain("Adoptive link");
  });
  expect((await row("Parents", "Alice")).textContent).not.toContain("Adoptive link");
  expect(sent).toEqual([
    {
      method: "PUT",
      path: `/api${treePath}/people/Ann/parentages/Bob-Ann-birth`,
      body: { version: 1, kind: "adoptive" },
    },
  ]);
  expect(document.activeElement).toBe(within(await row("Parents", "Bob")).getByRole("button", { name: "Change the link" }));
});

test("ONT-020: the link to a child is changed from the side of the parent too", async () => {
  const user = userEvent.setup();
  await openLink(user, "Bob", "Children", "Ann");
  await chooseKind(user, "Step link");
  await user.click(button("Save"));

  await waitFor(async () => {
    expect((await row("Children", "Ann")).textContent).toContain("Step link");
  });
  expect(sent[0]?.path).toBe(`/api${treePath}/people/Ann/parentages/Bob-Ann-birth`);
});

test("ONT-020: of two links to one parent, the user changes only one", async () => {
  parentages = [parentage("Ann", "Bob", "birth"), parentage("Ann", "Bob", "genetic")];
  const user = userEvent.setup();
  await openLink(user, "Ann", "Parents", "Bob", "Change the link: Genetic link");
  await chooseKind(user, "Guardian");
  await user.click(button("Save"));

  await waitFor(() => {
    expect(parentages.map(({ kind }) => kind)).toEqual(["birth", "guardian"]);
  });
  expect(await within(panel()).findByRole("button", { name: "Change the link: By birth" })).toBeDefined();
});

test.each([
  ["third_birth_parent", "A person can have only two birth parents. Choose another kind of link."],
  ["second_birth_father", "A person can have only one birth father. Choose another kind of link."],
  ["parentage_exists", "These two people already have a link of this kind."],
])("ONT-021: after the refusal %s, the page says why and shows the old value", async (code, text) => {
  parentages = [parentage("Ann", "Bob", "adoptive")];
  instead = (_, method) => (method === "PUT" ? refuse(code)() : undefined);
  const user = userEvent.setup();
  await openLink(user, "Ann", "Parents", "Bob");
  await chooseKind(user, "By birth");
  await user.click(button("Save"));

  expect((await within(panel()).findByRole("alert")).textContent).toBe(text);
  expect(kindButton().textContent).toContain("Adoptive link");
  await user.click(button("Cancel"));
  expect((await row("Parents", "Bob")).textContent).toContain("Adoptive link");
});

test("without a connection, the choice stays in the form", async () => {
  instead = (_, method) => (method === "PUT" ? Promise.reject(new TypeError("Failed to fetch")) : undefined);
  const user = userEvent.setup();
  await openLink(user, "Ann", "Parents", "Bob");
  await chooseKind(user, "Adoptive link");
  await user.click(button("Save"));

  expect((await within(panel()).findByRole("alert")).textContent).toBe("The server does not answer. Try again.");
  expect(kindButton().textContent).toContain("Adoptive link");
});

test("GEN-012: a couple without a kind says that nobody entered a marriage, and becomes a marriage", async () => {
  const user = userEvent.setup();
  await openLink(user, "Bob", "Partners", "Alice", "Change the couple");
  expect(within(panel()).getByText(/No marriage was entered for this couple/)).toBeDefined();
  expect(screen.getByRole<HTMLInputElement>("radio", { name: "Not known" }).checked).toBe(true);
  await user.click(screen.getByRole("radio", { name: "Marriage" }));
  await user.click(button("Save"));

  await waitFor(async () => {
    expect((await row("Partners", "Alice")).textContent).toContain("Marriage");
  });
  expect(sent).toEqual([{ method: "PUT", path: `/api${treePath}/unions/Alice-Bob/kind`, body: { value: "marriage" } }]);
});

test("GEN-012: the kind of a couple is cleared", async () => {
  const user = userEvent.setup();
  await openLink(user, "Kevin", "Partners", "Alice", "Change the couple");
  expect(within(panel()).queryByText(/No marriage was entered/)).toBeNull();
  await user.click(screen.getByRole("radio", { name: "Not known" }));
  await user.click(button("Save"));

  await waitFor(async () => {
    expect((await row("Partners", "Alice")).textContent).toContain("Kind not known");
  });
  expect(sent[0]?.body).toEqual({ seen: { id: "kind of Alice-Kevin", version: 1 } });
});

test("GEN-012: a couple is deleted after a question, and the child keeps both parents", async () => {
  const user = userEvent.setup();
  await openLink(user, "Alice", "Partners", "Bob", "Change the couple");
  await user.click(button("Delete the couple"));
  const question = screen.getByRole("alertdialog");
  expect(question.textContent).toContain("Alice");
  expect(question.textContent).toContain("Bob");
  expect(question.textContent).toContain("Both people stay in the tree");
  expect(question.textContent).toContain("children keep both parents");
  expect(document.activeElement).toBe(within(question).getByRole("button", { name: "Cancel" }));
  await user.click(deleteInQuestion());

  await waitFor(() => {
    expect(document.activeElement).toBe(button("Add a relative"));
  });
  expect(screen.queryByRole("alertdialog")).toBeNull();
  const partners = await within(panel()).findByRole("region", { name: "Partners" });
  expect(within(partners).getAllByRole("listitem")).toHaveLength(1);
  expect(await row("Children", "Ann")).toBeDefined();
  expect(sent).toEqual([{ method: "DELETE", path: `/api${treePath}/unions/Alice-Bob`, body: undefined }]);
  expect(parentages).toHaveLength(2);
});

test("ONT-020: a link is deleted after a question, and the focus goes to a button that is still there", async () => {
  const user = userEvent.setup();
  await openLink(user, "Ann", "Parents", "Bob");
  await user.click(button("Delete the link"));
  expect(screen.getByRole("alertdialog").textContent).toContain("Both people stay in the tree");
  expect(sent).toEqual([]);
  await user.click(deleteInQuestion());

  await waitFor(() => {
    expect(document.activeElement).toBe(button("Add a relative"));
  });
  const parents = await within(panel()).findByRole("region", { name: "Parents" });
  expect(within(parents).getAllByRole("listitem")).toHaveLength(1);
  expect(sent).toEqual([
    { method: "DELETE", path: `/api${treePath}/people/Ann/parentages/Bob-Ann-birth?version=1`, body: undefined },
  ]);
});

test("a deletion that the user cancels changes nothing", async () => {
  const user = userEvent.setup();
  await openLink(user, "Ann", "Parents", "Bob");
  await user.click(button("Delete the link"));
  await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Cancel" }));
  await user.click(button("Cancel"));

  expect(document.activeElement).toBe(within(await row("Parents", "Bob")).getByRole("button", { name: "Change the link" }));
  expect(sent).toEqual([]);
});

test("MAP-009: a change of an old link shows the newer kind, and the next save may replace it", async () => {
  const user = userEvent.setup();
  await openLink(user, "Ann", "Parents", "Bob");
  parentages = parentages.map((link) => (link.parentId === "Bob" ? { ...link, kind: "foster", version: 2 } : link));
  await chooseKind(user, "Adoptive link");
  await user.click(button("Save"));

  expect((await within(panel()).findByRole("alert")).textContent).toContain("Foster link");
  expect(kindButton().textContent).toContain("Adoptive link");
  await user.click(button("Save"));
  await waitFor(async () => {
    expect((await row("Parents", "Bob")).textContent).toContain("Adoptive link");
  });
  expect(sent.map(({ body }) => body)).toEqual([
    { version: 1, kind: "adoptive" },
    { version: 2, kind: "adoptive" },
  ]);
});

test("MAP-009: the user keeps the newer kind of a couple", async () => {
  const user = userEvent.setup();
  await openLink(user, "Bob", "Partners", "Alice", "Change the couple");
  unions = [union("Alice", "Bob", "living_together")];
  await user.click(screen.getByRole("radio", { name: "Marriage" }));
  await user.click(button("Save"));

  expect((await within(panel()).findByRole("alert")).textContent).toContain("Living together");
  await user.click(button("Use the newer values"));
  expect((await row("Partners", "Alice")).textContent).toContain("Living together");
  expect(unions[0]?.kind?.value).toBe("living_together");
});

test("MAP-009: a newer kind is shown before a couple is deleted", async () => {
  const user = userEvent.setup();
  await openLink(user, "Bob", "Partners", "Alice", "Change the couple");
  unions = [union("Alice", "Bob", "marriage")];
  await user.click(button("Delete the couple"));
  await user.click(deleteInQuestion());

  expect((await within(screen.getByRole("alertdialog")).findByRole("alert")).textContent).toContain("Marriage");
  expect(unions).toHaveLength(1);
  await user.click(deleteInQuestion());
  await waitFor(() => {
    expect(unions).toHaveLength(0);
  });
  expect(sent.at(-1)?.path).toContain("kindVersion=1");
});

test("a link that another window deleted gets a text, and the form can be closed", async () => {
  const user = userEvent.setup();
  await openLink(user, "Ann", "Parents", "Bob");
  parentages = parentages.filter(({ parentId }) => parentId !== "Bob");
  await chooseKind(user, "Adoptive link");
  await user.click(button("Save"));

  expect((await within(panel()).findByRole("alert")).textContent).toContain("does not exist any more");
  await user.click(button("Cancel"));
  await waitFor(() => {
    expect(document.activeElement).toBe(button("Add a relative"));
  });
});

test("a half-made change is not lost without a question, also when another form is closed", async () => {
  const user = userEvent.setup();
  await openLink(user, "Ann", "Parents", "Bob");
  await chooseKind(user, "Adoptive link");
  const sex = within(panel()).getByRole("region", { name: "Sex" });
  await user.click(within(sex).getByRole("button", { name: "Change" }));
  await user.click(within(sex).getByRole("button", { name: "Cancel" }));
  await user.click(button("Close"));

  expect(screen.getByRole("alertdialog").textContent).toContain("Leave without saving?");
  await act(async () => {
    await user.click(screen.getByRole("button", { name: "Discard changes" }));
  });
  await waitFor(() => {
    expect(screen.queryByRole("complementary")).toBeNull();
  });
});
