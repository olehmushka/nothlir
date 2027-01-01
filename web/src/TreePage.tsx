import { FormattedMessage } from "react-intl";
import { Link, useParams } from "react-router";

import { NameText } from "./NameText";
import { NotFoundPage } from "./NotFoundPage";
import { ReadingProblem } from "./ReadingProblem";
import { TreeSettings } from "./TreeSettings";
import { useTree } from "./trees";

export function TreePage() {
  const { treeId = "" } = useParams();
  const { data: tree, error, refetch } = useTree(treeId);

  if (tree !== undefined) {
    return (
      <>
        <h1>
          <NameText>{tree.name}</NameText>
        </h1>
        <p>
          <Link to={`/trees/${tree.id}/people`}>
            <FormattedMessage id="people.heading" />
          </Link>
        </p>
        <p>
          <Link to={`/trees/${tree.id}/people/new`}>
            <FormattedMessage id="person.add" />
          </Link>
        </p>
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
  // An address whose last part is not an ID at all is a bad request.
  if (error.problem === "notFound" || error.problem === "badRequest") {
    return <NotFoundPage />;
  }
  return <ReadingProblem onTryAgain={() => void refetch()} />;
}
