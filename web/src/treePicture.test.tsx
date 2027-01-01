import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";

import type { components } from "./api.gen";
import { LanguageProvider } from "./LanguageProvider";
import { manyPeople } from "./tree/families/manyPeople";
import { twoFamilies } from "./tree/families/twoFamilies";
import { TreePicture } from "./TreePicture";

type TreeView = components["schemas"]["TreeView"];
type ViewedPerson = components["schemas"]["ViewedPerson"];

const ann: ViewedPerson = {
  id: "Ann",
  generation: 0,
  name: { language: "uk", script: "Cyrl", original: true, fullName: "Ганна Коваль" },
  secondName: { language: "en", script: "Latn", original: false, fullName: "Ann Koval" },
  sex: "female",
};

/** The family in ONT-027. Everyone has one name, which is also their ID. */
const family: TreeView = {
  ...twoFamilies,
  people: twoFamilies.people.map((person) => ({
    ...person,
    name: { language: "en", script: "Latn", original: true, fullName: person.id },
  })),
};

beforeEach(() => {
  cleanup();
  localStorage.clear();
  // Most tests do not wait, so the tree jumps in them.
  vi.stubGlobal("matchMedia", () => ({ matches: true }));
});

function draw(view: TreeView, language = "en", chosenId?: string) {
  localStorage.setItem("nothlir.language", language);
  return render(
    <LanguageProvider>
      <TreePicture view={view} chosenId={chosenId} onChoose={() => undefined} onAdd={() => undefined} />
    </LanguageProvider>,
  );
}

function alone(person: ViewedPerson): TreeView {
  return { people: [person], parentages: [], unions: [] };
}

// The buttons for the size of the tree are in no row.
const cards = () => screen.getAllByRole("button").filter((button) => button.classList.contains("person-card"));
const rows = () => screen.getAllByRole("group").filter((group) => !group.classList.contains("tree-buttons"));
const namesIn = (row: string) =>
  within(screen.getByRole("group", { name: row }))
    .getAllByRole("button")
    .map((card) => card.querySelector("bdi")?.textContent);
const leftOf = (name: string) => parseFloat(screen.getByRole("button", { name }).style.left);

test("KIN-020, ONT-027: the nine people of the family are drawn, each one once", () => {
  draw(family);

  const names = cards().map((card) => card.querySelector("bdi")?.textContent);
  expect(names.toSorted()).toEqual(family.people.map(({ id }) => id).toSorted());
});

test("KIN-022: each couple and its children have one colour, which is not the colour of another couple", () => {
  const { container } = draw(family);

  const colours = [...container.querySelectorAll<SVGElement>(".tree-line")].map(({ style }) => style.stroke);
  expect(colours).toHaveLength(5);
  expect(new Set(colours).size).toBe(5);
});

test.each(["en", "he"])("KIN-025: the keyboard goes row by row, and in each row as people read in %s", (language) => {
  draw(family, language);

  const tops = rows().map((row) => within(row).getAllByRole("button"));
  expect(tops.flat()).toEqual(cards());
  expect(tops.map((row) => row.length)).toEqual([4, 5]);
  for (const row of tops) {
    const places = row.map(({ style }) => parseFloat(style.left));
    expect(places).toEqual(places.toSorted((a, b) => (language === "he" ? b - a : a - b)));
  }
});

test("KIN-025: in Hebrew the picture is the mirror of the one in English", () => {
  draw(family);
  const isBefore = leftOf("Antony") < leftOf("David");
  cleanup();
  draw(family, "he");

  expect(leftOf("Antony") > leftOf("David")).toBe(isBefore);
});

test("KIN-024: a card has the names in both languages, and the sex in words for a screen reader", () => {
  draw(alone(ann));

  const card = screen.getByRole("button", { name: "Ганна Коваль Ann Koval Female" });
  expect([...card.querySelectorAll("bdi")].map(({ textContent, lang }) => [textContent, lang])).toEqual([
    ["Ганна Коваль", "uk"],
    ["Ann Koval", "en"],
  ]);
});

test("KIN-024: without a second language, a card has one name", () => {
  const { id, generation, name } = ann;
  draw(alone({ id, generation, name }));

  expect(screen.getByRole("button", { name: "Ганна Коваль" }).querySelectorAll("bdi")).toHaveLength(1);
});

test("a card without a name says so", () => {
  draw(alone({ id: "Ann", generation: 0, sex: "male" }));

  expect(screen.getByRole("button", { name: "Name unknown Male" })).toBeDefined();
});

test("each row has a label with its generation", () => {
  draw(family);

  expect(namesIn("Parents")).toHaveLength(4);
  expect(namesIn("Brothers, sisters and partners")).toHaveLength(5);
});

test("distant rows have a neutral label with a number, and a person alone in the row has their own label", () => {
  // The person in the middle comes first, as in the answer of the server.
  const people = [0, -4, -3, -2, -1, 1, 2, 3].map((generation) => ({ id: String(generation), generation }));
  draw({ people, parentages: [], unions: [] });

  expect(rows().map((row) => row.getAttribute("aria-label"))).toEqual([
    "4 generations earlier",
    "3 generations earlier",
    "Grandparents",
    "Parents",
    "This person",
    "Children",
    "Grandchildren",
    "3 generations later",
  ]);
});

/** Where the tree is in its window, and how large it is. */
function viewOf(container: HTMLElement) {
  const style = container.querySelector<HTMLElement>(".tree-moving")?.style.transform ?? "";
  const [x = NaN, y = NaN, k = NaN] = (style.match(/-?[\d.]+(e-?\d+)?/g) ?? []).map(Number);
  return { x, y, k };
}

/** The place of a card in the window, which is 1280 pixels wide and 720 high in these tests. */
function boxOf(container: HTMLElement, card: HTMLElement) {
  const { x, y, k } = viewOf(container);
  const [left = NaN, top = NaN, width = NaN, height = NaN] = [
    card.style.left,
    card.style.top,
    card.style.width,
    card.style.height,
  ].map(parseFloat);
  return { left: left * k + x, top: top * k + y, right: (left + width) * k + x, bottom: (top + height) * k + y };
}

function expectVisible(container: HTMLElement, card: HTMLElement) {
  const { left, top, right, bottom } = boxOf(container, card);
  expect(left).toBeGreaterThanOrEqual(0);
  expect(top).toBeGreaterThanOrEqual(0);
  expect(right).toBeLessThanOrEqual(1280);
  expect(bottom).toBeLessThanOrEqual(720);
}

function pressButton(name: string) {
  fireEvent.click(screen.getByRole("button", { name }));
}

describe("MAP-007, D0011: in a tree of 2,000 people", () => {
  const many = manyPeople(2000);
  // The person in the middle comes first, and is far from all edges.
  const centre = "020-12a";
  const view: TreeView = {
    ...many,
    people: [...many.people].sort((a, b) => Number(b.id === centre) - Number(a.id === centre)),
  };

  test.each(["en", "he"])("only the cards near the visible part are in the page in %s", (language) => {
    const { container } = draw(view, language);

    expect(many.people.length).toBe(2000);
    expect(cards().length).toBeGreaterThan(20);
    expect(cards().length).toBeLessThan(150);
    expect(container.querySelectorAll(".tree-line").length).toBeLessThan(100);
    // The first and the last card of the tree are always there, because the keyboard comes in at them.
    for (const card of cards().slice(1, -1)) {
      const { left, top, right, bottom } = boxOf(container, card);
      expect(right).toBeGreaterThanOrEqual(-640);
      expect(left).toBeLessThanOrEqual(1280 + 640);
      expect(bottom).toBeGreaterThanOrEqual(-360);
      expect(top).toBeLessThanOrEqual(720 + 360);
    }
  });

  test.each(["en", "he"])("MAP-010: the tree moves to a chosen person who is far away in %s", (language) => {
    const { container } = draw(view, language, "000-00a");
    const chosen = cards().filter((card) => card.getAttribute("aria-current") === "true");

    expect(chosen).toHaveLength(1);
    for (const card of chosen) expectVisible(container, card);
  });

  test("the cards change when the tree moves", () => {
    const { container } = draw(view);
    const window = container.querySelector(".tree-window");
    if (!window) throw new Error("There is no window");
    const before = new Set(cards());
    fireEvent.mouseDown(window, { clientX: 1200, clientY: 300 });
    fireEvent.mouseMove(document, { clientX: -4000, clientY: 300 });
    fireEvent.mouseUp(document);

    expect(cards().length).toBeGreaterThan(10);
    expect(cards().length).toBeLessThan(150);
    expect(
      cards()
        .slice(1, -1)
        .filter((card) => before.has(card)),
    ).toEqual([]);
  });

  test.each(["en", "he"])("the keyboard goes from card to card through a whole row in %s", async (language) => {
    const user = userEvent.setup();
    const { container } = draw(view, language);
    const places: number[] = [];
    // This is the last button before the cards.
    container.querySelector<HTMLElement>(".tree-buttons > :last-child")?.focus();
    // A row has 50 people, so this also goes from the end of a row to the start of the next one.
    for (let step = 0; step < 60; step++) {
      await user.tab();
      const card = document.activeElement as HTMLElement;
      expect(card.classList.contains("person-card")).toBe(true);
      expectVisible(container, card);
      places.push(parseFloat(card.style.top) * 1e6 + parseFloat(card.style.left) * (language === "he" ? -1 : 1));
    }
    expect(new Set(places).size).toBe(60);
    expect(places).toEqual(places.toSorted((a, b) => a - b));
    expect(cards().length).toBeLessThan(150);
  }, 20_000);
});

test("KIN-028: a press on the chosen card brings it and its three buttons into the window again", async () => {
  const { container } = draw(family, "en", "Ann");
  const window = container.querySelector(".tree-window");
  const chosen = cards().find((card) => card.getAttribute("aria-current") === "true");
  if (!window || !chosen) throw new Error("There is no chosen card");
  // In its largest size, the tree can move so far that the card is outside.
  for (let press = 0; press < 3; press++) pressButton("Larger");
  fireEvent.mouseDown(window, { clientX: 640, clientY: 300 });
  fireEvent.mouseMove(document, { clientX: 640, clientY: 1000 });
  fireEvent.mouseUp(document);
  // Just after a movement, d3 stops the click that belongs to it.
  await new Promise((resolve) => setTimeout(resolve, 0));
  expect(boxOf(container, chosen).bottom).toBeGreaterThan(720);
  fireEvent.click(chosen);

  expectVisible(container, chosen);
  for (const name of ["Add a parent", "Add a partner", "Add a child"]) {
    expectVisible(container, screen.getByRole("button", { name }));
  }
});

describe("the buttons for the size", () => {
  test("make the tree larger and smaller, and stop at a limit", () => {
    const { container } = draw(family);
    expect(viewOf(container).k).toBe(1);
    pressButton("Larger");
    expect(viewOf(container).k).toBeCloseTo(1.4);
    for (let press = 0; press < 5; press++) pressButton("Larger");
    expect(viewOf(container).k).toBe(2);
    for (let press = 0; press < 15; press++) pressButton("Smaller");
    expect(viewOf(container).k).toBe(0.5);
  });

  test("show everyone", () => {
    const { container } = draw(manyPeople(200));
    pressButton("Show everyone");

    expect(cards()).toHaveLength(200);
    for (const card of cards()) expectVisible(container, card);
  });

  test("glide, but jump when the user wants less movement", async () => {
    vi.stubGlobal("matchMedia", () => ({ matches: false }));
    const { container } = draw(family);
    pressButton("Larger");
    expect(viewOf(container).k).toBe(1);
    // The second press counts from where the first one goes to.
    pressButton("Larger");
    await vi.waitFor(() => {
      expect(viewOf(container).k).toBeCloseTo(1.96);
    });
  });
});
