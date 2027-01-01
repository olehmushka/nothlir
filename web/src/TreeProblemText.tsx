import { FormattedMessage } from "react-intl";

import type { TreeProblem } from "./trees";

type Problem = Exclude<TreeProblem, "changed">;

const messageIds = {
  noConnection: "tree.noConnection",
  refused: "tree.refused",
  badRequest: "tree.refused",
  notFound: "tree.notFound",
  nameEmpty: "tree.nameEmpty",
  languagesEqual: "tree.languagesEqual",
  nameWithoutForm: "name.empty",
  noSharedParent: "relative.noSharedParent",
  notAParent: "relative.notAParent",
  ownAncestor: "relative.ownAncestor",
  ownParent: "relative.ownParent",
  ownPartner: "relative.ownPartner",
  parentageExists: "relative.parentageExists",
  secondBirthFather: "relative.secondBirthFather",
  secondBirthMother: "relative.secondBirthMother",
  thirdBirthParent: "relative.thirdBirthParent",
  thirdGeneticParent: "relative.thirdGeneticParent",
  unionExists: "relative.alreadyCouple",
} as const satisfies Record<Problem, string>;

/** The texts for a form about a person. */
export const personFormTexts = { notFound: "person.notFound" } as const;

/** The texts for a button that changes a person at once, where the user typed nothing. */
export const personButtonTexts = {
  noConnection: "person.noConnection",
  refused: "person.refused",
  badRequest: "person.refused",
  notFound: "person.notFound",
} as const;

/** The texts for a button that restores a deleted person. */
export const restoreTexts = { ...personButtonTexts, notFound: "restoration.notInList" } as const;

interface Props {
  problem: Problem;
  /** The texts that are different from the ones for a tree. */
  texts?: Partial<Record<Problem, string>>;
}

/** Says why the server did not do what the user asked. A screen reader reads it aloud. */
export function TreeProblemText({ problem, texts }: Props) {
  return (
    <p role="alert" className="problem">
      <FormattedMessage id={texts?.[problem] ?? messageIds[problem]} />
    </p>
  );
}
