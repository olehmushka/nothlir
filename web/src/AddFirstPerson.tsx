import { FormattedMessage } from "react-intl";
import { Link } from "react-router";

import { firstPersonState } from "./treeAddress";

/** The way out of an empty tree. */
export function AddFirstPerson({ treeId }: { treeId: string }) {
  return (
    <Link to={`/trees/${treeId}/people/new`} state={firstPersonState}>
      <FormattedMessage id="people.addFirst" />
    </Link>
  );
}
