// @vitest-environment node
import stylelint from "stylelint";
import { expect, test } from "vitest";

async function rulesBrokenBy(declaration: string) {
  // Stylelint looks for our configuration from the name of the file, as it does in "npm run lint".
  const { results } = await stylelint.lint({ code: `a { ${declaration}; }`, codeFilename: "src/example.css" });
  return results.flatMap(({ warnings }) => warnings.map(({ rule }) => rule));
}

test.each([
  "margin-left: 1px",
  "padding-right: 1px",
  "left: 0",
  "border-left: 1px solid",
  "border-right-color: red",
  "border-top-left-radius: 1px",
  "scroll-margin-left: 1px",
])("MAP-012: lint refuses the property in %s", async (declaration) => {
  expect(await rulesBrokenBy(declaration)).toEqual(["property-disallowed-list"]);
});

test.each([
  "text-align: right",
  "text-align: LEFT",
  "float: left",
  "clear: right",
  "justify-content: safe left",
  "margin: 0 1px 0 2px",
  "padding: 0 calc(1px + 2px) 0 var(--gap)",
  "inset: 0 auto 0 0",
])("MAP-012: lint refuses the value in %s", async (declaration) => {
  expect(await rulesBrokenBy(declaration)).toEqual(["declaration-property-value-disallowed-list"]);
});

test.each([
  "margin-inline-start: 1px",
  "inset-inline-end: 0",
  "border-start-start-radius: 1px",
  "text-align: start",
  "float: inline-end",
  "margin: 0 calc(1px + 2px) 3px",
])("MAP-012: lint allows %s", async (declaration) => {
  expect(await rulesBrokenBy(declaration)).toEqual([]);
});
