import { FormattedMessage } from "react-intl";
import { Link, useParams, useSearchParams } from "react-router";

import { AddFirstPerson } from "./AddFirstPerson";
import { MainName } from "./MainName";
import { NotFoundPage } from "./NotFoundPage";
import { ReadingProblem } from "./ReadingProblem";
import { centreName } from "./treeAddress";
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

/** Shows the person in the middle. Everyone else comes in T0046. */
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
  // The person in the middle is always the first one in the answer.
  const centre = view?.people[0];
  if (centre === undefined) {
    return error === null ? <Waiting /> : <ReadingProblem onTryAgain={() => void refetch()} />;
  }
  return (
    <Link className="person-card" to={`/trees/${treeId}/people/${centre.id}`}>
      <MainName forms={[centre.name, centre.secondName].filter((form) => form !== undefined)} />
    </Link>
  );
}

function Waiting() {
  return (
    <p>
      <FormattedMessage id="reading.waiting" />
    </p>
  );
}
