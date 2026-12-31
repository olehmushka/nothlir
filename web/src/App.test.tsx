import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { App } from "./App";

const summary = {
  en: "An application for genealogy",
  uk: "Застосунок для генеалогії",
  he: "יישום לגנאלוגיה",
};

const direction = { en: "ltr", uk: "ltr", he: "rtl" };

beforeEach(() => {
  localStorage.clear();
  window.history.replaceState(null, "", "/");
  document.documentElement.lang = "";
  document.documentElement.dir = "";
  setBrowserLanguage("en-US");
  // These tests are not about the server, so it never answers here.
  vi.spyOn(globalThis, "fetch").mockReturnValue(new Promise(() => undefined));
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

function setBrowserLanguage(tag: string) {
  vi.spyOn(navigator, "language", "get").mockReturnValue(tag);
}

function expectPageIn(language: keyof typeof summary) {
  expect(screen.getByText(summary[language])).toBeDefined();
  expect(document.documentElement.lang).toBe(language);
  // MAP-012: the direction always follows the language.
  expect(document.documentElement.dir).toBe(direction[language]);
}

async function chooseLanguage(name: string) {
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: /Language|Мова|שפה/ }));
  await user.click(screen.getByRole("option", { name }));
}

test("the page shows the heading Nothlir", () => {
  render(<App />);

  expect(screen.getByRole("heading", { level: 1, name: "Nothlir" })).toBeDefined();
});

test.each([
  ["uk", "uk"],
  ["uk-UA", "uk"],
  ["en-GB", "en"],
  ["he", "he"],
  ["he-IL", "he"],
  ["fr-FR", "en"],
] as const)("MAP-011: the first visit with a browser in %s is in %s", (tag, language) => {
  setBrowserLanguage(tag);

  render(<App />);

  expectPageIn(language);
});

test("MAP-011: the user changes the language without loading the page again", async () => {
  render(<App />);
  const heading = screen.getByRole("heading", { level: 1 });
  expectPageIn("en");

  await chooseLanguage("Українська");

  expectPageIn("uk");
  expect(screen.queryByText(summary.en)).toBeNull();
  expect(screen.getByRole("button", { name: /Мова/ })).toBeDefined();
  expect(screen.getByRole("heading", { level: 1 })).toBe(heading);
});

test("MAP-011, MAP-012: the texts and the direction follow each change of language", async () => {
  render(<App />);
  expectPageIn("en");

  await chooseLanguage("עברית");
  expectPageIn("he");
  expect(screen.getByRole("button", { name: /שפה/ })).toBeDefined();

  await chooseLanguage("Українська");
  expectPageIn("uk");

  await chooseLanguage("עברית");
  expectPageIn("he");

  await chooseLanguage("English");
  expectPageIn("en");
});

test("MAP-011: Hebrew is used when the page is opened again", async () => {
  const { unmount } = render(<App />);
  await chooseLanguage("עברית");
  unmount();
  document.documentElement.lang = "";
  document.documentElement.dir = "";

  render(<App />);

  expectPageIn("he");
});

test("MAP-011: the chosen language is used when the page is opened again", async () => {
  const { unmount } = render(<App />);
  await chooseLanguage("Українська");
  unmount();
  document.documentElement.lang = "";
  document.documentElement.dir = "";

  render(<App />);

  expectPageIn("uk");
});

test("MAP-011: a first visit does not save a language, so the page follows the browser", () => {
  const { unmount } = render(<App />);
  unmount();
  setBrowserLanguage("uk");

  render(<App />);

  expectPageIn("uk");
});

test.each(["xx", "", "toString"])(
  "MAP-011: the saved language %j, which we do not have, is treated as a first visit",
  (saved) => {
    localStorage.setItem("nothlir.language", saved);
    setBrowserLanguage("uk-UA");

    render(<App />);

    expectPageIn("uk");
  },
);

test("MAP-011: the language can change when the browser blocks storage", async () => {
  const block = () => {
    throw new DOMException("Storage is blocked", "SecurityError");
  };
  vi.spyOn(Storage.prototype, "getItem").mockImplementation(block);
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(block);

  render(<App />);
  expectPageIn("en");
  await chooseLanguage("Українська");

  expectPageIn("uk");
});

test("MAP-011: the language can be changed with only the keyboard", async () => {
  const user = userEvent.setup();
  render(<App />);

  await user.tab();
  expect(document.activeElement).toBe(screen.getByRole("link", { name: "Nothlir" }));
  await user.tab();
  expect(document.activeElement).toBe(screen.getByRole("button", { name: /Language/ }));
  await user.keyboard("{Enter}{ArrowDown}{Enter}");

  expectPageIn("uk");
  // React Aria gives the focus back to the button a moment after the list closes.
  await waitFor(() => {
    expect(document.activeElement).toBe(screen.getByRole("button", { name: /Мова/ }));
  });
});

test.each([
  ["en-US", "Page not found", "Go to the first page"],
  ["uk", "Сторінку не знайдено", "На головну сторінку"],
  ["he", "הדף לא נמצא", "לדף הראשי"],
])("in a browser in %s, an unknown address shows a page with a link to the first page", async (tag, heading, link) => {
  const user = userEvent.setup();
  setBrowserLanguage(tag);
  window.history.replaceState(null, "", "/no/such/page");
  render(<App />);

  expect(screen.getByRole("heading", { level: 1, name: heading })).toBeDefined();
  const language = screen.getByRole("button", { name: /Language|Мова|שפה/ });
  await user.click(screen.getByRole("link", { name: link }));

  expect(window.location.pathname).toBe("/");
  expect(screen.getByRole("heading", { level: 1, name: "Nothlir" })).toBeDefined();
  expect(screen.queryByText(heading)).toBeNull();
  // The frame stays, so the browser did not load the page again.
  expect(screen.getByRole("button", { name: /Language|Мова|שפה/ })).toBe(language);
});

test("the state of the server is in the frame of every page", () => {
  window.history.replaceState(null, "", "/no/such/page");
  render(<App />);

  const footer = screen.getByRole("contentinfo");
  expect(footer.contains(screen.getByRole("status"))).toBe(true);
});
