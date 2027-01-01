import { FormattedMessage } from "react-intl";
import { useParams } from "react-router";

import { NotFoundPage } from "./NotFoundPage";
import { ReadingProblem } from "./ReadingProblem";
import { useTree } from "./trees";
import { TreeSettings } from "./TreeSettings";

export function TreeSettingsPage() {
  const { treeId = "" } = useParams();
  const { data: tree, error, refetch } = useTree(treeId);

  if (tree !== undefined) {
    return (
      <>
        <h1>
          <FormattedMessage id="tree.settings" />
        </h1>
        <TreeSettings key={tree.id} tree={tree} />
      </>
    );
  }
  if (error === null) {
    return (
      <p>
        <FormattedMessage id="reading.waiting" />
      </p>
    );
  }
  // An address with a part that is not an ID at all is a bad request.
  if (error.problem === "notFound" || error.problem === "badRequest") {
    return <NotFoundPage />;
  }
  return <ReadingProblem onTryAgain={() => void refetch()} />;
}
