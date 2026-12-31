// @vitest-environment node
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { env } from "node:process";
import { afterEach, beforeEach, expect, test } from "vitest";

import packageJson from "./package.json";

let directory;

beforeEach(() => {
  directory = mkdtempSync(join(tmpdir(), "nothlir-messages-"));
  mkdirSync(join(directory, "src/messages"), { recursive: true });
});

afterEach(() => {
  rmSync(directory, { recursive: true });
});

// Runs the real command from package.json on invented language files, so a lost option also fails a test.
function checkMessages(files) {
  for (const [language, messages] of Object.entries(files)) {
    writeFileSync(join(directory, "src/messages", `${language}.json`), JSON.stringify(messages));
  }
  const { status, stdout, stderr } = spawnSync(packageJson.scripts["check:messages"], {
    cwd: directory,
    encoding: "utf8",
    env: { ...env, PATH: [join(import.meta.dirname, "node_modules/.bin"), env.PATH].join(delimiter) },
    shell: true,
  });
  return { status, output: stdout + stderr };
}

const en = { greeting: "Hello", people: "{count, plural, one {# person} other {# people}} in {place}" };
const uk = {
  greeting: "Вітаємо",
  people: "{count, plural, one {# особа} few {# особи} many {# осіб} other {# особи}} у {place}",
};

test("MAP-011: the check allows complete translations with the plural forms of each language", () => {
  expect(checkMessages({ en, uk })).toEqual({ status: 0, output: "" });
});

test("MAP-011: the check refuses a language without a key that English has", () => {
  const { status, output } = checkMessages({ en, uk: { people: uk.people } });

  expect(status).toBe(1);
  expect(output).toMatch(/Missing translation keys for locale uk:\s+greeting/);
});

test("MAP-011: the check refuses a key that English does not have", () => {
  const { status, output } = checkMessages({ en, uk: { ...uk, farewell: "Бувайте" } });

  expect(status).toBe(1);
  expect(output).toMatch(/Extra translation keys for locale uk:\s+farewell/);
});

test.each([
  ["loses {place}", "{count, plural, one {# особа} other {# особи}}"],
  ["loses {count}", "Особи у {place}"],
  ["writes {place} with a mistake", "{count, plural, one {# особа} other {# особи}} у {plase}"],
])("MAP-011: the check refuses a translation that %s", (_, people) => {
  const { status, output } = checkMessages({ en, uk: { ...uk, people } });

  expect(status).toBe(1);
  expect(output).toMatch(/structurally different from en:\s+people:/);
});
