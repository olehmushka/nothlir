import { FormattedMessage } from "react-intl";

import { useLanguage } from "./LanguageContext";
import { nameOfLanguage } from "./nameLanguages";
import { NameText } from "./NameText";
import type { NameForm } from "./people";
import "./person.css";

/** Shows all forms of one name, each with its language. */
export function NameForms({ forms }: { forms: NameForm[] }) {
  const { language: pageLanguage } = useLanguage();

  return (
    <dl className="name-forms">
      {forms.map(({ language, original, fullName }, index) => {
        const languageName = nameOfLanguage(pageLanguage.code, language);
        return (
          // One name can have several forms in the same language (GEN-042), and a form has no ID.
          <div key={index}>
            <dt>
              {original ? <FormattedMessage id="name.original" values={{ language: languageName }} /> : languageName}
            </dt>
            <dd>
              <NameText language={language}>{fullName}</NameText>
            </dd>
          </div>
        );
      })}
    </dl>
  );
}
