/**
 * Returns each visible text whose contrast is under 4.5 to 1 (MAP-013). It runs inside the page, so it can't use anything
 * outside itself. The formula is from WCAG 2: https://www.w3.org/TR/WCAG22/#dfn-contrast-ratio
 */
export function lowContrastTexts(): string[] {
  function channels(colour: string): number[] {
    const numbers = /^rgba?\(([^)]+)\)$/.exec(colour)?.[1]?.split(",").map(Number);
    if (numbers === undefined) {
      throw new Error(`The test can't read the colour ${colour}`);
    }
    return numbers;
  }

  function luminance(colour: string): number {
    const [red = 0, green = 0, blue = 0] = channels(colour).map((channel) => {
      const part = channel / 255;
      return part <= 0.04045 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
  }

  function backgroundOf(element: Element | null): string {
    for (let current = element; current !== null; current = current.parentElement) {
      const colour = getComputedStyle(current).backgroundColor;
      const opacity = channels(colour)[3] ?? 1;
      if (opacity === 1) {
        return colour;
      }
      if (opacity > 0) {
        throw new Error(`The test can't measure the half transparent background ${colour}`);
      }
    }
    throw new Error("The page has no background colour");
  }

  const low: string[] = [];
  const texts = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (texts.nextNode()) {
    const text = texts.currentNode.textContent?.trim();
    const element = texts.currentNode.parentElement;
    if (!text || element === null || !element.checkVisibility({ visibilityProperty: true })) {
      continue;
    }
    const colour = luminance(getComputedStyle(element).color);
    const background = luminance(backgroundOf(element));
    const contrast = (Math.max(colour, background) + 0.05) / (Math.min(colour, background) + 0.05);
    if (contrast < 4.5) {
      low.push(`${text}: ${contrast.toFixed(2)}`);
    }
  }
  return low;
}
