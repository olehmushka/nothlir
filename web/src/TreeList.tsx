import { FormattedMessage } from "react-intl";
import { Link } from "react-router";

import { NameText } from "./NameText";
import { ReadingProblem } from "./ReadingProblem";
import { useTrees } from "./trees";
import "./trees.css";

export function TreeList() {
  const { data: trees, isError, refetch } = useTrees();

  if (trees === undefined) {
    return isError ? (
      <ReadingProblem onTryAgain={() => void refetch()} />
    ) : (
      <p>
        <FormattedMessage id="reading.waiting" />
      </p>
    );
  }
  if (trees.length === 0) {
    return (
      <>
        <p>
          <FormattedMessage id="trees.none" />
        </p>
        <Link to="/trees/new">
          <FormattedMessage id="trees.createFirst" />
        </Link>
      </>
    );
  }
  return (
    <>
      <h2>
        <FormattedMessage id="trees.heading" />
      </h2>
      <ul className="tree-list">
        {trees.map(({ id, name }) => (
          <li key={id}>
            <Link to={`/trees/${id}`}>
              <NameText>{name}</NameText>
            </Link>
          </li>
        ))}
      </ul>
      <Link to="/trees/new">
        <FormattedMessage id="trees.create" />
      </Link>
    </>
  );
}
