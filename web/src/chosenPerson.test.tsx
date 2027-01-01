import { act, cleanup, render, screen, waitFor, within } from "@testing-library/react";
import { type UserEvent, userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { App } from "./App";
import { twoFamilies } from "./tree/families/twoFamilies";

type Schemas = components["schemas"];
type Kind = Schemas["ParentageKind"];

const treeId = "koval";
const treePath = `/trees/${treeId}`;
const women = ["Ann", "Alice", "Elizabeth", "Nicole"];

let first: Schemas["FirstPerson"];
let relatives: Record<string, Partial<Schemas["Relatives"]>>;
let surnames: Record<string, string>;
/** The versions that the page sent when it chose the first person. */
let sent: Schemas["FirstPerson"][];
/** A test can hold back or replace an answer here. */
let instead: ((path: string, method: string) => Promise<Response> | undefined) | undefined;

const nameForm = (id: string): Schemas["NameForm"] => {
  const surname = surnames[id];
  return {
    language: "en",
    script: "Latn",
    original: true,
    givenName: id,
    ...(surname !== undefined && { surname }),
    fullName: [id, surname].filter(Boolean).join(" "),
  };
};
const sexOf = (id: string) => (women.includes(id) ? "female" : "male");
const person = (id: string): Schemas["Person"] => ({
  id,
  version: 1,
  names: [{ id: `name of ${id}`, status: "open", version: 1, type: "birth", forms: [nameForm(id)] }],
  mainNameId: `name of ${id}`,
});
const parentage = (childId: string, parentId: string, kind: Kind): Schemas["Parentage"] => ({
  id: `${parentId}>${childId}:${kind}`,
  status: "open",
  version: 1,
  kind,
  childId,
  parentId,
});
const parent = (childId: string, personId: string, ...kinds: Kind[]): Schemas["RelatedParent"] => ({
  personId,
  parentages: kinds.map((kind) => parentage(childId, personId, kind)),
});
const child = (parentId: string, personId: string, ...kinds: Kind[]): Schemas["RelatedChild"] => ({
  ...parent(personId, parentId, ...kinds),
  personId,
  otherParents: [],
});
const partner = (personId: string, other: string): Schemas["RelatedPartner"] => ({
  personId,
  union: { id: `${personId}+${other}`, partnerIds: [personId, other] },
});
const sibling = (personId: string, birthParents: number, birthParentMissing = false): Schemas["RelatedSibling"] => ({
  personId,
  sharedParents: ["Alice", "Bob"].map((id, index) => ({ personId: id, birth: index < birthParents })),
  birthParentMissing,
});

async function serve(request: Request): Promise<Response> {
  const path = new URL(request.url).pathname;
  const special = instead?.(path, request.method);
  if (special !== undefined) return special;
  if (path === "/api/health") return Response.json({ status: "ok" });
  if (path === `/api${treePath}`) return Response.json({ id: treeId, version: 1, name: "Koval", mainLanguage: "en" });
  if (path === `/api${treePath}/first-person`) {
    if (request.method === "GET") return Response.json({ firstPerson: first });
    const choice = (await request.json()) as Schemas["FirstPerson"];
    sent.push(choice);
    if (choice.version !== first.version) {
      return Response.json({ code: "first_person_changed", firstPerson: first }, { status: 409 });
    }
    first = { ...choice, version: choice.version + 1 };
    return Response.json(first);
  }
  const [id = "", part] = path.slice(`/api${treePath}/people/`.length).split("/");
  if (!twoFamilies.people.some((someone) => someone.id === id)) {
    return Response.json({ code: "not_found" }, { status: 404 });
  }
  if (part === "tree-view") {
    const people = twoFamilies.people.map((someone) => ({ ...someone, name: nameForm(someone.id) }));
    return Response.json({
      ...twoFamilies,
      people: people.sort((a, b) => Number(b.id === id) - Number(a.id === id)),
    });
  }
  if (part === "relatives") {
    return Response.json({
      people: twoFamilies.people.map((someone) => ({ id: someone.id, name: nameForm(someone.id), sex: sexOf(someone.id) })),
      parents: [],
      partners: [],
      children: [],
      siblings: [],
      ...relatives[id],
    });
  }
  if (part === "names") {
    const { forms } = (await request.json()) as Schemas["NameChange"];
    surnames[id] = forms[0]?.surname ?? "";
  }
  return Response.json(person(id));
}

beforeEach(() => {
  localStorage.clear();
  localStorage.setItem("nothlir.language", "en");
  first = { version: 1, personId: "Ann" };
  surnames = {};
  relatives = {
    Ann: {
      parents: [parent("Ann", "Alice", "birth"), parent("Ann", "Bob", "birth")],
      partners: [partner("Antony", "Ann"), partner("David", "Ann")],
      children: [child("Ann", "Kevin", "birth")],
      siblings: [sibling("Chen", 2)],
    },
  };
  sent = [];
  instead = undefined;
  vi.stubGlobal("fetch", serve);
  vi.stubGlobal("matchMedia", () => ({ matches: true }));
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function open(path = treePath) {
  window.history.replaceState(null, "", path);
  render(<App />);
}

const address = () => window.location.pathname + window.location.search;
const panel = () => screen.getByRole("complementary", { name: "Chosen person" });
const noPanel = () => {
  expect(screen.queryByRole("complementary")).toBeNull();
};
const cards = () => screen.getAllByRole("button").filter((button) => button.classList.contains("person-card"));
const cardOf = (id: string) => {
  const card = cards().find(({ textContent }) => textContent.startsWith(id));
  if (card === undefined) throw new Error(`The tree does not show ${id}`);
  return card;
};
const inPanel = (name: string) => within(panel()).getByRole("button", { name });
const heading = (name: string) => within(panel()).findByRole("heading", { level: 2, name });

async function press(user: UserEvent, id: string) {
  await waitFor(() => cardOf(id));
  await user.click(cardOf(id));
}

/** Waits for the relatives and gives the text of everyone in the group. The name is the first button of a person. */
async function group(name: string) {
  const region = await within(panel()).findByRole("region", { name });
  return within(region)
    .getAllByRole("listitem")
    .map((item) => within(item).getAllByRole("button")[0]?.textContent.trim());
}

async function typeSurname(user: UserEvent, surname: string) {
  await user.click(within(await within(panel()).findByRole("region", { name: "Birth name" })).getByRole("button", { name: "Change" }));
  await user.type(within(panel()).getByRole("textbox", { name: "Surname at birth" }), surname);
}

test("KIN-027: a press on a card shows the names and the relatives of the person, and the tree stays", async () => {
  const user = userEvent.setup();
  open();
  await press(user, "Ann");

  expect(await heading("Ann")).toBeDefined();
  expect(await within(panel()).findByRole("region", { name: "Birth name" })).toBeDefined();
  expect(await group("Parents")).toEqual(["Alice", "Bob"]);
  expect(await group("Partners")).toEqual(["Antony Kind not known", "David Kind not known"]);
  expect(await group("Children")).toEqual(["Kevin"]);
  expect(await group("Brothers and sisters")).toEqual(["Chen"]);
  expect(cards()).toHaveLength(9);
  expect(cardOf("Ann").getAttribute("aria-current")).toBe("true");
  expect(address()).toBe(`${treePath}?person=Ann`);
});

test("KIN-027: a group without people is not shown", async () => {
  relatives = { Ann: { partners: [partner("David", "Ann")] } };
  open(`${treePath}?person=Ann`);

  await waitFor(async () => {
    expect(await group("Partners")).toEqual(["David Kind not known"]);
  });
  for (const name of ["Parents", "Children", "Brothers and sisters"]) {
    expect(within(panel()).queryByRole("region", { name })).toBeNull();
  }
});

test("KIN-027: a press on a relative chooses them, and only the button puts them in the middle", async () => {
  const user = userEvent.setup();
  open(`${treePath}?around=Ann&person=Ann`);
  await waitFor(() => inPanel("Chen"));
  expect(within(panel()).queryByRole("button", { name: "Show the tree around this person" })).toBeNull();
  await user.click(inPanel("Chen"));

  expect(await heading("Chen")).toBeDefined();
  expect(address()).toBe(`${treePath}?around=Ann&person=Chen`);
  expect(document.activeElement).toBe(panel());
  await user.click(await within(panel()).findByRole("button", { name: "Show the tree around this person" }));

  expect(address()).toBe(`${treePath}?around=Chen&person=Chen`);
  expect(await heading("Chen")).toBeDefined();
  await waitFor(() => {
    expect(cards()).toHaveLength(9);
  });
  expect(document.activeElement).toBe(panel());
});

test("'back' returns to the person who was chosen before", async () => {
  const user = userEvent.setup();
  open();
  await press(user, "Ann");
  await press(user, "Chen");
  await heading("Chen");
  act(() => {
    window.history.back();
  });

  expect(await heading("Ann")).toBeDefined();
});

test("KIN-027: the old address of a person opens the tree around them with the panel", async () => {
  open(`${treePath}/people/Chen`);

  await waitFor(() => {
    expect(address()).toBe(`${treePath}?around=Chen&person=Chen`);
  });
  await screen.findByRole("complementary");
  expect(await heading("Chen")).toBeDefined();
  await waitFor(() => {
    expect(cards()).toHaveLength(9);
  });
});

test("KIN-026: the user makes the chosen person the first one of the tree", async () => {
  const user = userEvent.setup();
  open(`${treePath}?around=Ann&person=Chen`);
  await user.click(await within(await screen.findByRole("complementary")).findByRole("button", { name: "Make this person the first one" }));

  expect(await within(panel()).findByText("The tree opens around this person.")).toBeDefined();
  expect(sent).toEqual([{ version: 1, personId: "Chen" }]);
  expect(within(panel()).queryByRole("button", { name: "Make this person the first one" })).toBeNull();
  expect(document.activeElement).toBe(panel());
  expect(address()).toBe(`${treePath}?around=Ann&person=Chen`);
});

test("MAP-009: when another window chose the first person, the page names them and the user decides", async () => {
  const user = userEvent.setup();
  open(`${treePath}?around=Ann&person=Chen`);
  const button = await within(await screen.findByRole("complementary")).findByRole("button", { name: "Make this person the first one" });
  first = { version: 2, personId: "Nicole" };
  await user.click(button);

  const alert = await within(panel()).findByRole("alert");
  await waitFor(() => {
    expect(alert.textContent).toContain("Nicole");
  });
  expect(first.personId).toBe("Nicole");
  await user.click(inPanel("Make this person the first one"));

  expect(await within(panel()).findByText("The tree opens around this person.")).toBeDefined();
  expect(sent.map(({ version }) => version)).toEqual([1, 2]);
  expect(within(panel()).queryByRole("alert")).toBeNull();
});

test("KIN-004: a half-brother is marked, and so is a brother for whom a parent is not known", async () => {
  relatives = {
    Ann: {
      siblings: [
        sibling("Chen", 2, false),
        sibling("Antony", 1),
        sibling("Nicole", 1),
        sibling("David", 1, true),
        sibling("Kevin", 0, true),
      ],
    },
  };
  open(`${treePath}?person=Ann`);
  await screen.findByRole("complementary");

  expect(await group("Brothers and sisters")).toEqual([
    "Chen",
    "Antony Half-brother",
    "Nicole Half-sister",
    "David Full or half is unknown",
    "Kevin No shared birth parent is known",
  ]);
});

test("the kind of a link is shown when it is not birth", async () => {
  relatives = {
    Ann: {
      parents: [parent("Ann", "Alice", "birth", "genetic"), parent("Ann", "Bob", "adoptive")],
      children: [child("Ann", "Kevin", "step", "guardian"), child("Ann", "Nicole", "foster"), child("Ann", "David", "other")],
    },
  };
  open(`${treePath}?person=Ann`);
  await screen.findByRole("complementary");

  expect(await group("Parents")).toEqual(["Alice Genetic link", "Bob Adoptive link"]);
  expect(await group("Children")).toEqual(["Kevin Step link, Guardian", "Nicole Foster link", "David Other link"]);
});

test.each(["the card", "the panel"])("Escape closes the panel from %s, and the focus returns to the card", async (place) => {
  const user = userEvent.setup();
  open();
  await press(user, "Chen");
  await heading("Chen");
  if (place === "the card") {
    act(() => {
      cardOf("Chen").focus();
    });
  }
  await user.keyboard("{Escape}");

  await waitFor(noPanel);
  await waitFor(() => {
    expect(document.activeElement).toBe(cardOf("Chen"));
  });
  expect(address()).toBe(treePath);
});

test("the button closes the panel too", async () => {
  const user = userEvent.setup();
  open(`${treePath}?around=Ann&person=Chen`);
  await user.click(within(await screen.findByRole("complementary")).getByRole("button", { name: "Close" }));

  await waitFor(noPanel);
  expect(address()).toBe(`${treePath}?around=Ann`);
});

test("Escape in an open list closes only the list", async () => {
  const user = userEvent.setup();
  open(`${treePath}?person=Ann`);
  await screen.findByRole("complementary");
  await user.click(await within(panel()).findByRole("button", { name: "Add a name" }));
  await user.click(within(panel()).getByRole("button", { name: /Add the name in another language/ }));
  expect(screen.getByRole("listbox")).toBeDefined();
  await user.keyboard("{Escape}");

  await waitFor(() => {
    expect(screen.queryByRole("listbox")).toBeNull();
  });
  expect(panel()).toBeDefined();
  expect(within(panel()).getByRole("button", { name: "Save" })).toBeDefined();
});

test("half-typed changes are not lost without a question when the user presses another card", async () => {
  const user = userEvent.setup();
  open(`${treePath}?person=Ann`);
  await screen.findByRole("complementary");
  await typeSurname(user, "Koval");
  await user.click(cardOf("Chen"));
  await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Keep editing" }));

  expect(screen.queryByRole("alertdialog")).toBeNull();
  expect(within(panel()).getByRole<HTMLInputElement>("textbox", { name: "Surname at birth" }).value).toBe("Koval");
  expect(address()).toBe(`${treePath}?person=Ann`);

  await user.click(cardOf("Chen"));
  await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Discard changes" }));
  expect(await heading("Chen")).toBeDefined();
  // The question is only about the form that is gone now.
  await user.click(cardOf("Ann"));
  expect(await heading("Ann")).toBeDefined();
  expect(screen.queryByRole("alertdialog")).toBeNull();
});

test.each(["Escape", "the button"])("half-typed changes are not lost without a question with %s", async (way) => {
  const user = userEvent.setup();
  open(`${treePath}?person=Ann`);
  await screen.findByRole("complementary");
  await typeSurname(user, "Koval");
  const close = () => (way === "Escape" ? user.keyboard("{Escape}") : user.click(inPanel("Close")));
  await close();
  expect(screen.getByRole("alertdialog")).toBeDefined();
  // This closes only the question.
  await user.keyboard("{Escape}");
  expect(screen.queryByRole("alertdialog")).toBeNull();
  expect(within(panel()).getByRole<HTMLInputElement>("textbox", { name: "Surname at birth" }).value).toBe("Koval");

  await close();
  await user.click(screen.getByRole("button", { name: "Discard changes" }));
  await waitFor(noPanel);
  await waitFor(() => {
    expect(document.activeElement).toBe(cardOf("Ann"));
  });
});

test("the choice of a sex is a half-typed change too, and a form that was only opened is not", async () => {
  const user = userEvent.setup();
  open(`${treePath}?person=Ann`);
  await screen.findByRole("complementary");
  const sex = await within(panel()).findByRole("region", { name: "Sex" });
  await user.click(within(sex).getByRole("button", { name: "Change" }));
  await user.click(cardOf("Chen"));
  expect(await heading("Chen")).toBeDefined();

  await user.click(within(await within(panel()).findByRole("region", { name: "Sex" })).getByRole("button", { name: "Change" }));
  await user.click(screen.getByRole("radio", { name: "Male" }));
  await user.click(cardOf("Ann"));
  expect(screen.getByRole("alertdialog")).toBeDefined();
});

test("the form stays when the tree is shown around the person who is being changed", async () => {
  const user = userEvent.setup();
  open(`${treePath}?around=Ann&person=Chen`);
  await screen.findByRole("complementary");
  await typeSurname(user, "Koval");
  await user.click(inPanel("Show the tree around this person"));

  await waitFor(() => {
    expect(address()).toBe(`${treePath}?around=Chen&person=Chen`);
  });
  expect(screen.queryByRole("alertdialog")).toBeNull();
  expect(within(panel()).getByRole<HTMLInputElement>("textbox", { name: "Surname at birth" }).value).toBe("Koval");
});

test("after a name is saved, the card has it at once, and the tree never goes away", async () => {
  const user = userEvent.setup();
  open(`${treePath}?person=Ann`);
  await screen.findByRole("complementary");
  await typeSurname(user, "Koval");
  const chen = cardOf("Chen");
  let answer: (() => void) | undefined;
  instead = (path) => {
    if (!path.endsWith("/tree-view")) return undefined;
    instead = undefined;
    return new Promise((resolve) => {
      answer = () => {
        resolve(serve(new Request(`${window.location.origin}${path}`)));
      };
    });
  };
  await user.click(inPanel("Save"));
  await waitFor(() => {
    expect(answer).toBeDefined();
  });

  expect(await heading("Ann Koval")).toBeDefined();
  expect(cardOf("Chen")).toBe(chen);
  answer?.();
  await waitFor(() => {
    expect(cardOf("Ann").textContent).toContain("Ann Koval");
  });
  expect(cardOf("Chen")).toBe(chen);
});

test("when the page can't read the relatives, it says so and can try again", async () => {
  const user = userEvent.setup();
  instead = (path) => (path.endsWith("/relatives") ? Promise.reject(new TypeError("Failed to fetch")) : undefined);
  open(`${treePath}?person=Ann`);
  const alert = await within(await screen.findByRole("complementary")).findByRole("alert");
  instead = undefined;
  await user.click(within(alert).getByRole("button", { name: "Try again" }));

  expect(await group("Brothers and sisters")).toEqual(["Chen"]);
});

test("a chosen person who is not in the tree gets a text, and the panel can be closed", async () => {
  const user = userEvent.setup();
  open(`${treePath}?around=Ann&person=Nobody`);

  expect(await within(await screen.findByRole("complementary")).findByText(/does not exist any more/)).toBeDefined();
  await user.click(inPanel("Close"));
  await waitFor(noPanel);
});
