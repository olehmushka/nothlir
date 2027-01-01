const letters = new Intl.Segmenter(undefined, { granularity: "grapheme" });

/** Gives the first letter of the first and of the last word of a name. */
export function initialsOf(name: string): string {
  const words = name.trim().split(/\s+/);
  return [words[0], words.length > 1 ? words.at(-1) : undefined]
    .map((word = "") => [...letters.segment(word)][0]?.segment ?? "")
    .join("");
}
