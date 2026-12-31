import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";

import { NameText } from "./NameText";

afterEach(cleanup);

// jsdom does not lay out text. The test proves that the name is alone in a "bdi" element without a
// fixed direction. The browser then takes the direction from the letters of the name.
test.each([
  ["rtl", "Olena Koval"],
  ["ltr", "נועה לוי"],
])("MAP-012: in a page that goes %s, the name %s keeps its own direction", (pageDirection, name) => {
  render(
    <p dir={pageDirection}>
      1. <NameText>{name}</NameText> (1890)
    </p>,
  );

  const element = screen.getByText(name);
  expect(element.tagName).toBe("BDI");
  expect(element.textContent).toBe(name);
  expect(element.hasAttribute("dir")).toBe(false);
});
