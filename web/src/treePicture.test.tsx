import { cleanup, render, screen, within } from "@testing-library/react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { beforeEach, expect, test } from "vitest";

import type { components } from "./api.gen";
import { LanguageProvider } from "./LanguageProvider";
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
});

function draw(view: TreeView, language = "en") {
  localStorage.setItem("nothlir.language", language);
  const router = createMemoryRouter([{ path: "*", element: <TreePicture treeId="koval" view={view} /> }]);
  return render(
    <LanguageProvider>
      <RouterProvider router={router} />
    </LanguageProvider>,
  );
}

function alone(person: ViewedPerson): TreeView {
  return { people: [person], parentages: [], unions: [] };
}

const cards = () => screen.getAllByRole("button");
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

  const tops = screen.getAllByRole("group").map((row) => within(row).getAllByRole("button"));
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
  const people = [-4, -3, -2, -1, 0, 1, 2, 3].map((generation) => ({ id: String(generation), generation }));
  draw({ people, parentages: [], unions: [] });

  expect(screen.getAllByRole("group").map((row) => row.getAttribute("aria-label"))).toEqual([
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
