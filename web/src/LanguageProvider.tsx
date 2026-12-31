import { type ReactNode, useLayoutEffect, useState } from "react";
import { I18nProvider } from "react-aria-components";
import { IntlProvider } from "react-intl";

import { LanguageContext } from "./LanguageContext";
import { firstLanguage, type Language, saveLanguage } from "./languages";

/** The one place that sets the language for our texts, for React Aria and for the document. */
export function LanguageProvider({ children }: { children: ReactNode }) {
  const [language, setLanguage] = useState(firstLanguage);

  useLayoutEffect(() => {
    document.documentElement.lang = language.code;
    document.documentElement.dir = language.direction;
  }, [language]);

  function changeLanguage(next: Language) {
    saveLanguage(next);
    setLanguage(next);
  }

  return (
    <LanguageContext value={{ language, changeLanguage }}>
      <I18nProvider locale={language.code}>
        <IntlProvider locale={language.code} messages={language.messages}>
          {children}
        </IntlProvider>
      </I18nProvider>
    </LanguageContext>
  );
}
