import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { MainName } from "./MainName";
import { NewerValue } from "./NewerValue";
import { mainForms, usePerson } from "./people";
import { personButtonTexts, TreeProblemText } from "./TreeProblemText";
import type { Tree } from "./trees";
import { useChooseFirstPerson, useFirstPerson } from "./treeView";

interface Props {
  tree: Tree;
  personId: string;
  /** The button is gone then, so something else needs the focus. */
  onChosen: () => void;
}

/** Makes the person the one around whom the tree opens (KIN-026), or says that they are this person already. */
export function FirstPersonChoice({ tree, personId, onChosen }: Props) {
  const { data: start } = useFirstPerson(tree.id);
  const choose = useChooseFirstPerson(tree.id);
  const first = start?.firstPerson;
  const isFirst = first?.personId === personId;
  const problem = choose.error?.problem;

  return (
    <>
      {/* A screen reader reads each change in this element aloud, so the element itself always stays on the page. */}
      <p aria-live="polite" className="first-person">
        {isFirst && <FormattedMessage id="view.isFirst" />}
      </p>
      {first !== undefined && !isFirst && (
        <>
          {problem === "changed" && (
            <NewerValue
              text={
                <FormattedMessage
                  id="view.firstChanged"
                  values={{ name: <NameOfPerson key="name" tree={tree} personId={first.personId} /> }}
                />
              }
            />
          )}
          {problem !== undefined && problem !== "changed" && (
            <TreeProblemText problem={problem} texts={personButtonTexts} />
          )}
          <div className="button-row">
            <Button
              onPress={() => {
                if (!choose.isPending) {
                  choose.mutate({ version: first.version, personId }, { onSuccess: onChosen });
                }
              }}
            >
              <FormattedMessage id="view.makeFirst" />
            </Button>
          </div>
        </>
      )}
    </>
  );
}

function NameOfPerson({ tree, personId }: { tree: Tree; personId: string }) {
  const { data: person } = usePerson(tree.id, personId);
  return person === undefined ? <FormattedMessage id="reading.waiting" /> : <MainName forms={mainForms(person, tree)} />;
}
