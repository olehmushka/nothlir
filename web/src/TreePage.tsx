import { FormattedMessage } from "react-intl";
import { Link, useParams, useSearchParams } from "react-router";

import { AddFirstPerson } from "./AddFirstPerson";
import { NotFoundPage } from "./NotFoundPage";
import { ReadingProblem } from "./ReadingProblem";
import { centreName } from "./treeAddress";
import { TreePicture } from "./TreePicture";
import { useTree } from "./trees";
import { useFirstPerson, useTreeView } from "./treeView";
import "./tree.css";

/** The main page of a tree (KIN-026). The line with its name and tabs is in the frame. */
export function TreePage() {
  const { treeId = "" } = useParams();
  const [address] = useSearchParams();
  const { data: tree, error, refetch } = useTree(treeId);

  if (tree !== undefined) {
    const centre = address.get(centreName) ?? "";
    return (
      <div className="tree-view">
        {centre === "" ? <AroundFirst treeId={tree.id} /> : <Around treeId={tree.id} personId={centre} />}
      </div>
    );
  }
  if (error === null) {
    return <Waiting />;
  }
  // An address whose last part is not an ID at all is a bad request.
  if (error.problem === "notFound" || error.problem === "badRequest") {
    return <NotFoundPage />;
  }
  return <ReadingProblem onTryAgain={() => void refetch()} />;
}

/** Asks the server who is first, because the address does not say who is in the middle. */
function AroundFirst({ treeId }: { treeId: string }) {
  const { data: start, isError, refetch } = useFirstPerson(treeId);

  if (start === undefined) {
    return isError ? <ReadingProblem onTryAgain={() => void refetch()} /> : <Waiting />;
  }
  if (start.firstPerson === undefined) {
    return (
      <>
        <p>
          <FormattedMessage id="people.none" />
        </p>
        <AddFirstPerson treeId={treeId} />
      </>
    );
  }
  return <Around treeId={treeId} personId={start.firstPerson.personId} />;
}

/** Shows the tree around a person. */
function Around({ treeId, personId }: { treeId: string; personId: string }) {
  const { data: view, error, refetch } = useTreeView(treeId, personId);

  // This comes before the data, because another window can delete a person whom this page still remembers.
  if (error?.problem === "notFound" || error?.problem === "badRequest") {
    return (
      <>
        <p>
          <FormattedMessage id="view.notInTree" />
        </p>
        <Link to={`/trees/${treeId}`}>
          <FormattedMessage id="view.aroundFirst" />
        </Link>
      </>
    );
  }
  if (view === undefined) {
    return error === null ? <Waiting /> : <ReadingProblem onTryAgain={() => void refetch()} />;
  }
  return <TreePicture treeId={treeId} view={view} />;
}

function Waiting() {
  return (
    <p>
      <FormattedMessage id="reading.waiting" />
    </p>
  );
}
