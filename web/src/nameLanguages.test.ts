import { afterEach, expect, test, vi } from "vitest";

import { nameLanguages } from "./nameLanguages";

afterEach(() => {
  vi.restoreAllMocks();
});

test("TRE-009: languages that the browser can't name are at the end, with their codes", () => {
  // Chromium knows fewer names than Node.js. For example, it has none for Chechen and Ossetic.
  class FewerNames extends Intl.DisplayNames {
    override of(code: string) {
      return code === "ce" || code === "os" ? undefined : super.of(code);
    }
  }
  vi.spyOn(Intl, "DisplayNames").mockImplementation(FewerNames);

  const languages = nameLanguages("en");

  expect(languages.slice(0, 2).map(({ name }) => name)).toEqual(["Ukrainian", "English"]);
  expect(languages.slice(-3).map(({ name }) => name)).toEqual(["Zulu", "ce", "os"]);
  expect(languages).toHaveLength(183);
});
