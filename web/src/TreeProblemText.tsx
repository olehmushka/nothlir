import { FormattedMessage } from "react-intl";

import type { TreeProblem } from "./trees";

const messageIds = {
  noConnection: "tree.noConnection",
  refused: "tree.refused",
  badRequest: "tree.refused",
  notFound: "tree.notFound",
  nameEmpty: "tree.nameEmpty",
  languagesEqual: "tree.languagesEqual",
} as const;

/** Says why the server did not save a form. A screen reader reads it aloud. */
export function TreeProblemText({ problem }: { problem: Exclude<TreeProblem, "changed"> }) {
  return (
    <p role="alert" className="problem">
      <FormattedMessage id={messageIds[problem]} />
    </p>
  );
}
