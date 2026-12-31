// @vitest-environment node
import { ESLint } from "eslint";
import { expect, test } from "vitest";

const rule = "formatjs/no-literal-string-in-jsx";
const eslint = new ESLint({ ruleFilter: ({ ruleId }) => ruleId === rule });

// The first run loads the types of the project, which can be slow.
const timeout = 60_000;

async function rulesBrokenBy(jsx: string) {
  // ESLint chooses our configuration from the name of the file. The file must exist, but its content is not used.
  const results = await eslint.lintText(`export const example = ${jsx};`, { filePath: "src/App.tsx" });
  return results.flatMap(({ messages }) => messages.map(({ ruleId }) => ruleId));
}

test.each([
  "<p>Hello</p>",
  "<>Hello</>",
  "<h1>Another name</h1>",
  '<p>{"Hello"}</p>',
  "<p>{`Hello ${name}`}</p>",
  '<p>{isOpen ? "Open" : null}</p>',
  '<p>{isOpen && "Open"}</p>',
  '<p title="Hello" />',
  '<img alt="Hello" />',
  '<input placeholder="Hello" />',
  '<button aria-label="Hello" />',
  '<Button aria-label="Hello" />',
  '<Slider aria-valuetext="Hello" />',
  '<Dialog title="Hello" />',
  '<Select placeholder="Hello" />',
  '<TextField label="Hello" />',
  '<ListBoxItem textValue="Hello" />',
  '<FormattedMessage id="greeting" defaultMessage="Hello" />',
])("MAP-011: lint refuses the text in %s", { timeout }, async (jsx) => {
  expect(await rulesBrokenBy(jsx)).toEqual([rule]);
});

test.each([
  '<p><FormattedMessage id="greeting" /></p>',
  '<p title={intl.formatMessage({ id: "greeting" })} />',
  "<h1>{applicationName}</h1>",
  '<Popover className="language-list" />',
])("MAP-011: lint allows %s", { timeout }, async (jsx) => {
  expect(await rulesBrokenBy(jsx)).toEqual([]);
});
