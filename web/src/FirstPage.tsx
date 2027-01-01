import { FormattedMessage } from "react-intl";

import { applicationName } from "./applicationName";
import { TreeList } from "./TreeList";

export function FirstPage() {
  return (
    <>
      <h1>{applicationName}</h1>
      <p>
        <FormattedMessage id="home.summary" />
      </p>
      <TreeList />
    </>
  );
}
