import { createContext, useContext } from "react";

import type { Language } from "./languages";

interface LanguageState {
  language: Language;
  changeLanguage: (next: Language) => void;
}

export const LanguageContext = createContext<LanguageState | null>(null);

export function useLanguage(): LanguageState {
  const state = useContext(LanguageContext);
  if (state === null) {
    throw new Error("useLanguage needs a LanguageProvider above it");
  }
  return state;
}
