import { FormattedMessage } from "react-intl";

import { applicationName } from "./applicationName";

export function FirstPage() {
  return (
    <>
      <h1>{applicationName}</h1>
      <p>
        <FormattedMessage id="home.summary" />
      </p>
    </>
  );
}
