import { expect, test } from "vitest";

import html from "../index.html?raw";

test("MAP-010: the page uses the real width of the screen", () => {
  const page = new DOMParser().parseFromString(html, "text/html");
  const viewport = page.querySelector('meta[name="viewport"]');

  expect(viewport?.getAttribute("content")).toBe("width=device-width, initial-scale=1");
});
