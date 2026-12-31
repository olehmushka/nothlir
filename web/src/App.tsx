import { FormattedMessage } from "react-intl";

import { LanguageProvider } from "./LanguageProvider";
import { LanguageSelect } from "./LanguageSelect";

export function App() {
  return (
    <LanguageProvider>
      <main>
        {/* The name of the application is not translated. */}
        <h1>Nothlir</h1>
        <p>
          <FormattedMessage id="home.summary" />
        </p>
        <LanguageSelect />
      </main>
    </LanguageProvider>
  );
}
