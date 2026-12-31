import { FormattedMessage } from "react-intl";

import { LanguageProvider } from "./LanguageProvider";
import { LanguageSelect } from "./LanguageSelect";

// The name of the application is the same in every language, so it is not in the language files.
const applicationName = "Nothlir";

export function App() {
  return (
    <LanguageProvider>
      <main>
        <h1>{applicationName}</h1>
        <p>
          <FormattedMessage id="home.summary" />
        </p>
        <LanguageSelect />
      </main>
    </LanguageProvider>
  );
}
