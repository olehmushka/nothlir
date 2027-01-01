import { Fragment } from "react";
import { FormattedMessage } from "react-intl";

import { NameText } from "./NameText";
import type { NameForm } from "./people";
import "./person.css";

// It also keeps two names apart for a screen reader.
const space = " ";

/** Shows a person by the forms of their main name, such as the ones in the main and the second language of the tree. */
export function MainName({ forms }: { forms: NameForm[] }) {
  if (forms.length === 0) {
    return <FormattedMessage id="name.unknown" />;
  }
  return (
    <span className="main-forms">
      {forms.map(({ language, fullName }, index) => (
        // Both forms can be in the same language, when the original takes the place of a missing one.
        <Fragment key={index}>
          {index > 0 && space}
          <NameText language={language}>{fullName}</NameText>
        </Fragment>
      ))}
    </span>
  );
}
