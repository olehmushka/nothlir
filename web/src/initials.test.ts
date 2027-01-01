import { expect, test } from "vitest";

import { initialsOf } from "./initials";

test.each([
  ["Olena Koval", "OK"],
  ["  Олена Іванівна   Коваль ", "ОК"],
  ["Olena", "O"],
  ["", ""],
  // This letter has two parts, and they stay together.
  ["E\u0301va Koval", "E\u0301K"],
])("the initials of '%s' are '%s'", (name, initials) => {
  expect(initialsOf(name)).toBe(initials);
});
