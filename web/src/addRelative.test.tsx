import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import { type UserEvent, userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";
import en from "./messages/en.json";
import he from "./messages/he.json";
import uk from "./messages/uk.json";
import { twoFamilies } from "./tree/families/twoFamilies";

type Schemas = components["schemas"];

const treePath = "/trees/koval";
/** The server gives this ID to the person whom a test adds. */
const added = "Maya";

let relatives: Partial<Schemas["Relatives"]>;
/** What the page sent, with the person from whom the form was opened. */
let sent: { from: string; body: Schemas["NewRelative"] }[];
/** The people around whom the tree has the new person. */
let seenFrom: string[];
/** The people in the list of the tree. */
let listed: string[];
/** A test can hold back or replace the answer to a new relative here. */
let instead: (() => Promise<Response>) | undefined;

const nameForm = (id: string): Schemas["NameForm"] => ({
  language: "en",
  script: "Latn",
  original: true,
  givenName: id,
  fullName: id,
});
const person = (id: string): Schemas["Person"] => ({
  id,
  version: 1,
  names: [{ id: `name of ${id}`, status: "open", version: 1, type: "birth", forms: [nameForm(id)] }],
  mainNameId: `name of ${id}`,
});
const parent = (personId: string): Schemas["RelatedParent"] => ({
  personId,
  parentages: [{ id: `${personId}>Ann`, status: "open", version: 1, kind: "birth", childId: "Ann", parentId: personId }],
});
const partner = (personId: string): Schemas["RelatedPartner"] => ({
  personId,
  union: { id: `${personId}+Ann`, partnerIds: [personId, "Ann"] },
});

/** The tree around a person. Maya is a child of the person from whom she was added. */
function viewAround(id: string): Schemas["TreeView"] {
  const people = twoFamilies.people.map((someone) => ({ ...someone, name: nameForm(someone.id) }));
  const parentages = [...twoFamilies.parentages];
  const from = sent[0]?.from;
  if (from !== undefined && sent[0]?.body.person !== undefined && instead === undefined && seenFrom.includes(id)) {
    const generation = (people.find((someone) => someone.id === from)?.generation ?? 0) + 1;
    people.push({ id: added, generation, name: nameForm(added) });
    parentages.push({ id: `${from}>${added}`, kind: "birth", childId: added, parentId: from });
  }
  return { ...twoFamilies, parentages, people: people.sort((a, b) => Number(b.id === id) - Number(a.id === id)) };
}

async function serve(request: Request): Promise<Response> {
  const { pathname: path, searchParams } = new URL(request.url);
  if (path === "/api/health") return Response.json({ status: "ok" });
  if (path === `/api${treePath}`) return Response.json({ id: "koval", version: 1, name: "Koval", mainLanguage: "en" });
  if (path === `/api${treePath}/first-person`) return Response.json({ firstPerson: { version: 1, personId: "Ann" } });
  if (path === `/api${treePath}/people`) {
    const start = searchParams.get("nameStart")?.toLowerCase() ?? "";
    const found = listed.filter((id) => id.toLowerCase().startsWith(start));
    return Response.json({
      people: found.map((id) => ({ id, name: nameForm(id), secondName: { ...nameForm(`${id} (uk)`), language: "uk" } })),
    });
  }
  const [id = "", part] = path.slice(`/api${treePath}/people/`.length).split("/");
  if (part === "tree-view") return Response.json(viewAround(id));
  if (part === "relatives" && request.method === "POST") {
    const body = (await request.json()) as Schemas["NewRelative"];
    sent.push({ from: id, body });
    return instead?.() ?? Response.json(person(body.personId ?? added), { status: 201 });
  }
  if (part === "relatives") {
    return Response.json({
      people: twoFamilies.people.map((someone) => ({ id: someone.id, name: nameForm(someone.id) })),
      parents: [],
      partners: [],
      children: [],
      siblings: [],
      ...relatives,
    });
  }
  return Response.json(person(id));
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  relatives = { parents: [parent("Alice"), parent("Bob")], partners: [partner("Antony"), partner("David")] };
  sent = [];
  seenFrom = twoFamilies.people.map(({ id }) => id);
  listed = twoFamilies.people.map(({ id }) => id);
  instead = undefined;
  vi.stubGlobal("fetch", serve);
  vi.stubGlobal("matchMedia", () => ({ matches: true }));
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const refuse = (code: string) => () => Promise.resolve(Response.json({ code }, { status: 422 }));
const address = () => window.location.pathname + window.location.search;
const panel = () => screen.getByRole("complementary");
const inPanel = (role: string, name: string) => within(panel()).getByRole(role, { name });
const isChecked = (role: string, name: string) => (inPanel(role, name) as HTMLInputElement).checked;
const givenName = () => inPanel("textbox", "Given name") as HTMLInputElement;
const cardOf = (id: string) => document.getElementById(`card-${id}`);

/** Opens the page with a chosen person, and then the form with one of the buttons. */
async function openForm(button: string, { search = "?person=Ann", texts = en } = {}): Promise<UserEvent> {
  const user = userEvent.setup();
  window.history.replaceState(null, "", treePath + search);
  render(<App />);
  await user.click(await screen.findByRole("button", { name: button }));
  await within(await screen.findByRole("form")).findByRole("button", { name: texts["tree.save"] });
  return user;
}

/** Where the card is in the window of the tree. */
function placeOf(id: string) {
  const numbers = document.querySelector<HTMLElement>(".tree-moving")?.style.transform.match(/-?[\d.]+(e-?\d+)?/g);
  const [x = NaN, y = NaN, k = NaN] = (numbers ?? []).map(Number);
  const { left = "", top = "" } = cardOf(id)?.style ?? {};
  return { k, left: parseFloat(left) * k + x, top: parseFloat(top) * k + y };
}

function expectSamePlace(id: string, before: ReturnType<typeof placeOf>) {
  const now = placeOf(id);
  expect(now.k).toBeCloseTo(before.k);
  expect(now.left).toBeCloseTo(before.left);
  expect(now.top).toBeCloseTo(before.top);
}

test("KIN-028: only the chosen card has the three buttons, and each opens the form with its link", async () => {
  const user = await openForm("Add a parent");
  const relations = () => within(inPanel("radiogroup", "Relation to this person")).getAllByRole("radio").length;
  expect(relations()).toBe(2);
  expect(inPanel("radio", "Father")).toBeDefined();

  await user.click(screen.getByRole("button", { name: "Add a child" }));
  expect(relations()).toBe(2);
  expect(inPanel("radio", "Daughter")).toBeDefined();

  await user.click(screen.getByRole("button", { name: "Add a partner" }));
  expect(within(panel()).queryByRole("radiogroup", { name: "Relation to this person" })).toBeNull();
  await user.click(inPanel("button", "Save"));
  await waitFor(() => {
    expect(sent).toEqual([{ from: "Ann", body: { relation: "partner", person: { names: [] } } }]);
  });
});

test("KIN-028: the new person is in the tree and chosen, and the first one stays in the same place", async () => {
  const user = await openForm("Add a child", { search: "?person=Chen" });
  const before = placeOf("Chen");
  await user.click(inPanel("radio", "Daughter"));
  await user.type(givenName(), added);
  await user.click(inPanel("button", "Save"));

  expect(await within(panel()).findByRole("heading", { level: 2, name: added })).toBeDefined();
  expect(address()).toBe(`${treePath}?person=${added}`);
  expect(cardOf(added)?.getAttribute("aria-current")).toBe("true");
  expectSamePlace("Chen", before);
  expect(screen.queryByRole("form")).toBeNull();
  await waitFor(() => {
    expect(document.activeElement).toBe(panel());
  });
});

test("KIN-028: a new person who is too far from the middle is shown too, and the first one stays in the same place", async () => {
  seenFrom = ["Nicole"];
  const user = await openForm("Add a child", { search: "?around=Ann&person=Nicole" });
  const before = placeOf("Nicole");
  await user.click(inPanel("radio", "Son"));
  await user.click(inPanel("button", "Save"));

  await waitFor(() => {
    expect(address()).toBe(`${treePath}?around=Nicole&person=${added}`);
  });
  await waitFor(() => {
    expect(cardOf(added)?.getAttribute("aria-current")).toBe("true");
  });
  expectSamePlace("Nicole", before);
});

test("GEN-018: 'daughter' fills in the sex, and the user can change it", async () => {
  const user = await openForm("Add a relative");
  expect(within(inPanel("radiogroup", "Relation to this person")).getAllByRole("radio")).toHaveLength(7);
  await user.click(inPanel("radio", "Daughter"));
  expect(isChecked("radio", "Female")).toBe(true);
  await user.click(inPanel("radio", "Brother"));
  expect(isChecked("radio", "Male")).toBe(true);
  // This link says nothing about the sex.
  await user.click(inPanel("radio", "Partner"));
  expect(isChecked("radio", "Unknown")).toBe(true);
  await user.click(inPanel("radio", "Daughter"));
  await user.type(givenName(), added);
  await user.click(inPanel("radio", "Other"));
  await user.click(inPanel("button", "Save"));

  await waitFor(() => {
    expect(sent[0]?.body).toEqual({
      relation: "child",
      kind: "birth",
      otherParentId: "David",
      person: {
        names: [{ type: "birth", forms: [{ language: "en", original: true, givenName: added }] }],
        sex: "other",
      },
    });
  });
});

test("GEN-018: the form asks for the relation when nobody chose one", async () => {
  const user = await openForm("Add a relative");
  await user.click(inPanel("button", "Save"));
  expect(within(panel()).getByRole("alert").textContent).toBe(en["relative.choose"]);
  expect(sent).toEqual([]);

  await user.click(inPanel("radio", "Partner"));
  expect(within(panel()).queryByRole("alert")).toBeNull();
});

test("GEN-024: David is suggested for a child of Ann, and with 'not known' the child is linked only to Ann", async () => {
  const user = await openForm("Add a child");
  expect(isChecked("radio", "David")).toBe(true);
  expect(inPanel("radio", "Antony")).toBeDefined();
  await user.click(inPanel("radio", "Son"));
  await user.click(inPanel("radio", "Not known"));
  await user.click(inPanel("button", "Save"));

  await waitFor(() => {
    expect(sent).toEqual([
      { from: "Ann", body: { relation: "child", kind: "birth", person: { names: [], sex: "male" } } },
    ]);
  });
});

test("ONT-020: the user chooses the kind of the link to a parent", async () => {
  const user = await openForm("Add a parent");
  await user.click(inPanel("radio", "Mother"));
  await user.click(within(panel()).getByRole("button", { name: /Kind of link/ }));
  await user.click(screen.getByRole("option", { name: "Adoptive link" }));
  await user.click(inPanel("button", "Save"));

  await waitFor(() => {
    expect(sent[0]?.body).toEqual({ relation: "parent", kind: "adoptive", person: { names: [], sex: "female" } });
  });
});

test("GEN-011: the user can choose one shared parent only", async () => {
  const user = await openForm("Add a relative");
  await user.click(inPanel("radio", "Sister"));
  expect([isChecked("checkbox", "Alice"), isChecked("checkbox", "Bob")]).toEqual([true, true]);
  await user.click(inPanel("checkbox", "Bob"));
  await user.click(inPanel("button", "Save"));

  await waitFor(() => {
    expect(sent[0]?.body).toEqual({
      relation: "sibling",
      sharedParentIds: ["Alice"],
      person: { names: [], sex: "female" },
    });
  });
});

test("GEN-011: without a known parent, the form says that one without a name is added", async () => {
  relatives = {};
  const user = await openForm("Add a relative");
  await user.click(inPanel("radio", "Brother"));
  expect(within(panel()).getByText(en["relative.noParents"])).toBeDefined();
  await user.click(inPanel("button", "Save"));

  await waitFor(() => {
    expect(sent[0]?.body).toEqual({ relation: "sibling", person: { names: [], sex: "male" } });
  });
});

const reasons = {
  no_shared_parent: "relative.noSharedParent",
  not_a_parent: "relative.notAParent",
  own_ancestor: "relative.ownAncestor",
  own_parent: "relative.ownParent",
  own_partner: "relative.ownPartner",
  parentage_exists: "relative.parentageExists",
  second_birth_father: "relative.secondBirthFather",
  second_birth_mother: "relative.secondBirthMother",
  third_birth_parent: "relative.thirdBirthParent",
  third_genetic_parent: "relative.thirdGeneticParent",
} as const;

test.each(Object.entries(reasons))("ONT-021: the form says why the server refused with %s", async (code, message) => {
  instead = refuse(code);
  const user = await openForm("Add a parent");
  await user.click(inPanel("radio", "Father"));
  await user.type(givenName(), added);
  await user.click(inPanel("button", "Save"));

  expect((await within(panel()).findByRole("alert")).textContent).toBe(en[message]);
  expect(givenName().value).toBe(added);
  expect(isChecked("radio", "Father")).toBe(true);

  // After a correction, the same form can be saved.
  instead = undefined;
  await user.click(inPanel("button", "Save"));
  expect(await within(panel()).findByRole("heading", { level: 2, name: added })).toBeDefined();
  expect(sent).toHaveLength(2);
});

test.each([
  ["en", en],
  ["uk", uk],
  ["he", he],
] as const)("MAP-011: the reason is in the language of the page in %s, and the typed name stays", async (language, texts) => {
  localStorage.setItem("nothlir.language", language);
  instead = refuse("second_birth_father");
  const user = await openForm(texts["relative.addParent"], { texts });
  await user.click(inPanel("radio", texts["relative.father"]));
  await user.type(inPanel("textbox", texts["name.givenName"]), added);
  await user.click(inPanel("button", texts["tree.save"]));

  expect((await within(panel()).findByRole("alert")).textContent).toBe(texts["relative.secondBirthFather"]);
  expect((inPanel("textbox", texts["name.givenName"]) as HTMLInputElement).value).toBe(added);
});

test("MAP-010: a second press does not add the person twice", async () => {
  let answer: (() => void) | undefined;
  instead = () =>
    new Promise((resolve) => {
      answer = () => {
        instead = undefined;
        resolve(Response.json(person(added), { status: 201 }));
      };
    });
  const user = await openForm("Add a partner");
  await user.dblClick(inPanel("button", "Save"));
  await waitFor(() => {
    expect(answer).toBeDefined();
  });
  await user.click(inPanel("button", "Save"));
  answer?.();
  // The form is still there for a moment after the answer.
  await user.click(inPanel("button", "Save"));

  expect(await within(panel()).findByRole("heading", { level: 2, name: added })).toBeDefined();
  expect(sent).toHaveLength(1);
});

test("half-typed values are not lost without a question, and 'cancel' returns to the person", async () => {
  const user = await openForm("Add a parent");
  await user.type(givenName(), added);
  await user.click(screen.getByRole("button", { name: "Add a child" }));
  await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Keep editing" }));
  expect(givenName().value).toBe(added);

  await user.click(screen.getByRole("button", { name: "Add a child" }));
  await user.click(screen.getByRole("button", { name: "Discard changes" }));
  expect(givenName().value).toBe("");
  expect(inPanel("radio", "Son")).toBeDefined();

  await user.click(inPanel("button", "Cancel"));
  expect(screen.queryByRole("form")).toBeNull();
  expect(document.activeElement).toBe(panel());
  expect(await within(panel()).findByRole("region", { name: "Partners" })).toBeDefined();
});

test("a person who was added after the user left the form is not chosen", async () => {
  let answer: (() => void) | undefined;
  instead = () =>
    new Promise((resolve) => {
      answer = () => {
        instead = undefined;
        resolve(Response.json(person(added), { status: 201 }));
      };
    });
  const user = await openForm("Add a child");
  await user.click(inPanel("radio", "Son"));
  await user.click(inPanel("button", "Save"));
  await user.click(inPanel("button", "Cancel"));
  await waitFor(() => {
    expect(answer).toBeDefined();
  });
  answer?.();

  await waitFor(() => {
    expect(cardOf(added)).not.toBeNull();
  });
  expect(address()).toBe(`${treePath}?person=Ann`);
});

/** Opens the form, and goes from a new person to someone who is in the tree already. */
async function openChoice(button: string): Promise<UserEvent> {
  const user = await openForm(button);
  await user.click(inPanel("radio", "Someone in the tree"));
  await within(panel()).findByRole("listbox", { name: "People" });
  return user;
}

const find = () => inPanel("searchbox", en["people.find"]) as HTMLInputElement;
const found = () =>
  within(panel())
    .queryAllByRole("option")
    .map((row) => row.textContent);
const press = (user: UserEvent, id: string) => user.click(within(panel()).getByRole("option", { name: new RegExp(`^${id}`) }));
const alertText = async () => (await within(panel()).findByRole("alert")).textContent;

test("GEN-010, GEN-051: the user finds Antony by the start of his name, and makes him a partner of Ann", async () => {
  relatives = {};
  const user = await openChoice("Add a partner");
  expect(within(panel()).queryByRole("textbox", { name: "Given name" })).toBeNull();
  // Ann can't be her own relative. Everyone else has the name in both languages.
  expect(found()).toHaveLength(8);
  expect(found().some((text) => text.startsWith("Ann "))).toBe(false);

  // "Enter" in the field does not send the form.
  await user.type(find(), "ant{Enter}");
  await waitFor(() => {
    expect(found()).toEqual(["Antony Antony (uk)"]);
  });
  expect(within(panel()).queryByRole("alert")).toBeNull();
  await press(user, "Antony");
  expect(document.activeElement).toBe(inPanel("button", "Choose someone else"));
  expect(within(panel()).queryByRole("listbox")).toBeNull();
  await user.click(inPanel("button", "Save"));

  expect(await within(panel()).findByRole("heading", { level: 2, name: "Antony" })).toBeDefined();
  expect(sent).toEqual([{ from: "Ann", body: { relation: "partner", personId: "Antony" } }]);
  expect(cardOf("Antony")?.getAttribute("aria-current")).toBe("true");
});

test("GEN-010: the form asks for a person when nobody was chosen, and the choice can be changed", async () => {
  const user = await openChoice("Add a parent");
  // The button says the link, and the person has their own sex.
  expect(within(panel()).queryByRole("radio", { name: "Father" })).toBeNull();
  await user.click(inPanel("button", "Save"));
  expect(await alertText()).toBe(en["relative.choosePerson"]);
  expect(sent).toEqual([]);

  await press(user, "Kevin");
  expect(within(panel()).queryByRole("alert")).toBeNull();
  await user.click(inPanel("button", "Choose someone else"));
  expect(document.activeElement).toBe(find());
  await press(user, "Elizabeth");
  await user.click(inPanel("button", "Save"));
  await waitFor(() => {
    expect(sent).toEqual([{ from: "Ann", body: { relation: "parent", kind: "birth", personId: "Elizabeth" } }]);
  });
});

test("GEN-010: a person from the tree can be any relative, and the typed name is not sent", async () => {
  const user = await openForm("Add a relative");
  await user.type(givenName(), added);
  await user.click(inPanel("radio", "Someone in the tree"));
  await within(panel()).findByRole("listbox");
  await user.click(inPanel("radio", "Brother"));
  await press(user, "Chen");
  await user.click(inPanel("button", "Save"));
  await waitFor(() => {
    expect(sent[0]?.body).toEqual({ relation: "sibling", sharedParentIds: ["Alice", "Bob"], personId: "Chen" });
  });
});

test("the form can be saved again when the choice was changed while the server did not answer yet", async () => {
  let answer: (() => void) | undefined;
  instead = () =>
    new Promise((resolve) => {
      answer = () => {
        instead = undefined;
        resolve(Response.json({ code: "own_ancestor" }, { status: 422 }));
      };
    });
  const user = await openChoice("Add a parent");
  await press(user, "Chen");
  await user.click(inPanel("button", "Save"));
  await waitFor(() => {
    expect(answer).toBeDefined();
  });
  await user.click(inPanel("button", "Choose someone else"));
  answer?.();
  expect(await alertText()).toBe(en["relative.ownAncestor"]);
  await press(user, "Kevin");
  expect(within(panel()).queryByRole("alert")).toBeNull();
  await user.click(inPanel("button", "Save"));
  await waitFor(() => {
    expect(sent[1]?.body.personId).toBe("Kevin");
  });
});

test("the focus stays on the choice between a new person and one from the tree", async () => {
  const user = await openChoice("Add a parent");
  await press(user, "Kevin");
  await user.click(inPanel("radio", "A new person"));
  await user.keyboard("{ArrowDown}");
  expect(inPanel("button", "Choose someone else")).toBeDefined();
  expect(document.activeElement).toBe(inPanel("radio", "Someone in the tree"));
});

test("the page says when nobody is found, and when nobody else is in the tree", async () => {
  const user = await openChoice("Add a partner");
  await user.type(find(), "zzz");
  expect(await within(panel()).findByText(en["people.noneFound"])).toBeDefined();
  cleanup();

  listed = ["Ann"];
  const again = await openForm("Add a partner");
  await again.click(inPanel("radio", "Someone in the tree"));
  expect(await within(panel()).findByText(en["relative.nobodyElse"])).toBeDefined();
});

test("ONT-022: a parent who is a descendant is refused, and the page says why", async () => {
  instead = refuse("own_ancestor");
  const user = await openChoice("Add a parent");
  await press(user, "Chen");
  await user.click(inPanel("button", "Save"));
  expect(await alertText()).toBe(en["relative.ownAncestor"]);
  // The choice is still there.
  expect(inPanel("button", "Choose someone else")).toBeDefined();
});

test("ONT-021: after a third birth parent is refused, the page offers another kind of link", async () => {
  instead = refuse("third_birth_parent");
  const user = await openChoice("Add a parent");
  await press(user, "Kevin");
  await user.click(inPanel("button", "Save"));
  expect(await alertText()).toBe(en["relative.thirdBirthParent"]);
  const kind = inPanel("button", "By birth Kind of link");
  await waitFor(() => {
    expect(document.activeElement).toBe(kind);
  });

  instead = undefined;
  await user.keyboard("{Enter}");
  await user.click(screen.getByRole("option", { name: "Adoptive link" }));
  await user.click(inPanel("button", "Save"));
  await waitFor(() => {
    expect(sent[1]?.body).toEqual({ relation: "parent", kind: "adoptive", personId: "Kevin" });
  });
});

test("ONT-023: for a couple that exists, the page shows it", async () => {
  instead = () =>
    Promise.resolve(Response.json({ code: "union_exists", union: partner("Antony").union }, { status: 409 }));
  const user = await openChoice("Add a partner");
  await press(user, "Antony");
  await user.click(inPanel("button", "Save"));
  expect(await alertText()).toBe(en["relative.alreadyCouple"]);

  await user.click(inPanel("button", "Show Ann and Antony Antony (uk) in the tree"));
  expect(await within(panel()).findByRole("heading", { level: 2, name: "Antony" })).toBeDefined();
  expect(address()).toBe(`${treePath}?person=Antony`);
  expect(cardOf("Ann")).not.toBeNull();
  expect(screen.queryByRole("alertdialog")).toBeNull();
});

test.each([
  ["parentage_exists", "relative.siblingLinked"],
  ["third_birth_parent", "relative.siblingHasParents"],
  ["second_birth_mother", "relative.siblingHasParents"],
] as const)("GEN-011: for a brother from the tree, %s has a text about the shared parents", async (code, message) => {
  instead = refuse(code);
  const user = await openChoice("Add a relative");
  await user.click(inPanel("radio", "Brother"));
  await press(user, "Chen");
  await user.click(inPanel("button", "Save"));
  expect(await alertText()).toBe(en[message]);
});

test("GEN-011: when only the brother has known parents, the page says from whom to add the link", async () => {
  relatives = {};
  instead = refuse("no_shared_parent");
  const user = await openChoice("Add a relative");
  await user.click(inPanel("radio", "Brother"));
  await press(user, "Chen");
  await user.click(inPanel("button", "Save"));
  expect(await alertText()).toBe(en["relative.siblingParentsKnown"]);
});
