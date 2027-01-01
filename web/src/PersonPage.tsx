import { FormattedMessage } from "react-intl";
import { useParams } from "react-router";

import { NotFoundPage } from "./NotFoundPage";
import { usePerson } from "./people";
import { PersonDetails } from "./PersonDetails";
import { ReadingProblem } from "./ReadingProblem";
import { useTree } from "./trees";

export function PersonPage() {
  const { treeId = "", personId = "" } = useParams();
  // The tree says in which languages the heading shows the name.
  const tree = useTree(treeId);
  const person = usePerson(treeId, personId);

  if (tree.data !== undefined && person.data !== undefined) {
    return <PersonDetails key={person.data.id} person={person.data} tree={tree.data} />;
  }
  const problems = [tree.error?.problem, person.error?.problem];
  // An address with a part that is not an ID at all is a bad request.
  if (problems.includes("notFound") || problems.includes("badRequest")) {
    return <NotFoundPage />;
  }
  if (tree.isError || person.isError) {
    return (
      <ReadingProblem
        onTryAgain={() => {
          for (const question of [tree, person]) {
            if (question.isError) {
              void question.refetch();
            }
          }
        }}
      />
    );
  }
  return (
    <p>
      <FormattedMessage id="reading.waiting" />
    </p>
  );
}
