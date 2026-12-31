import en from "./messages/en.json";
import he from "./messages/he.json";
import uk from "./messages/uk.json";

// The only list of languages. Each name is written in its own language.
export const languages = [
  { code: "en", name: "English", direction: "ltr", messages: en },
  { code: "uk", name: "Українська", direction: "ltr", messages: uk },
  { code: "he", name: "עברית", direction: "rtl", messages: he },
] as const;

export type Language = (typeof languages)[number];

const [english] = languages;
const storageKey = "nothlir.language";

export function findLanguage(code: unknown): Language | undefined {
  return languages.find((language) => language.code === code);
}

export function firstLanguage(): Language {
  return findLanguage(readSavedCode()) ?? browserLanguage() ?? english;
}

export function saveLanguage(language: Language) {
  try {
    localStorage.setItem(storageKey, language.code);
  } catch {
    // The browser can block storage. The choice then lasts until the page is closed.
  }
}

function readSavedCode(): string | null {
  try {
    return localStorage.getItem(storageKey);
  } catch {
    return null;
  }
}

function browserLanguage(): Language | undefined {
  // The browser can add a region, such as "uk-UA". Only the language matters here.
  return findLanguage(navigator.language.split("-")[0]?.toLowerCase());
}
