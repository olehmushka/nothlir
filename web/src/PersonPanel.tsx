import type { Ref } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { FirstPersonChoice } from "./FirstPersonChoice";
import { MainName } from "./MainName";
import { mainForms, usePerson } from "./people";
import { PersonDetails } from "./PersonDetails";
import { ReadingProblem } from "./ReadingProblem";
import { RelativeGroups } from "./RelativeGroups";
import { RelativeForm, type RelativeLink } from "./RelativeForm";
import type { Tree } from "./trees";

interface Props {
  ref: Ref<HTMLElement>;
  tree: Tree;
  personId: string;
  isInMiddle: boolean;
  onChoose: (personId: string) => void;
  onShowAround: () => void;
  /** Puts the focus on the panel, when the pressed button is gone. */
  onFocus: () => void;
  /** Tells if an open form holds something that is not saved. */
  onTyped: (hasTyped: boolean) => void;
  /** The open form for a new relative of this person. */
  form: RelativeLink | undefined;
  onOpenForm: (link: RelativeLink) => void;
  onCloseForm: () => void;
  /** Prepares the page for the new person, and gives the function that shows them. */
  onAdded: (personId: string) => Promise<() => void>;
  onClose: () => void;
}

/** Shows the chosen person next to the tree (KIN-027). */
export function PersonPanel({ ref, onClose, ...rest }: Props) {
  const intl = useIntl();
  return (
    <aside ref={ref} className="person-panel" tabIndex={-1} aria-label={intl.formatMessage({ id: "view.chosenPerson" })}>
      <div className="panel-top">
        <Button onPress={onClose}>
          <FormattedMessage id="view.closePanel" />
        </Button>
      </div>
      {/* A new key for each person, so that nothing of the one before stays. */}
      <ChosenPerson key={rest.personId} {...rest} />
    </aside>
  );
}

function ChosenPerson({
  tree,
  personId,
  isInMiddle,
  onChoose,
  onShowAround,
  onFocus,
  onTyped,
  form,
  onOpenForm,
  onCloseForm,
  onAdded,
}: Omit<Props, "ref" | "onClose">) {
  const { data: person, error, refetch } = usePerson(tree.id, personId);

  if (person === undefined) {
    // An address with a part that is not an ID at all is a bad request.
    if (error?.problem === "notFound" || error?.problem === "badRequest") {
      return (
        <p>
          <FormattedMessage id="person.notFound" />
        </p>
      );
    }
    return error === null ? (
      <p>
        <FormattedMessage id="reading.waiting" />
      </p>
    ) : (
      <ReadingProblem onTryAgain={() => void refetch()} />
    );
  }
  const heading = (
    <h2>
      <MainName forms={mainForms(person, tree)} />
    </h2>
  );
  if (form !== undefined) {
    return (
      <>
        {heading}
        {/* A new key for each button, so that nothing of the form before stays. */}
        <RelativeForm
          key={form}
          tree={tree}
          personId={personId}
          link={form}
          onTyped={onTyped}
          onAdded={onAdded}
          onCancel={onCloseForm}
        />
      </>
    );
  }
  return (
    <>
      {heading}
      {!isInMiddle && (
        <div className="button-row">
          <Button
            onPress={() => {
              onShowAround();
              onFocus();
            }}
          >
            <FormattedMessage id="view.aroundThis" />
          </Button>
        </div>
      )}
      <FirstPersonChoice tree={tree} personId={personId} onChosen={onFocus} />
      <PersonDetails person={person} tree={tree} onTyped={onTyped} />
      <Button
        className="react-aria-Button add-relative"
        onPress={() => {
          onOpenForm("any");
        }}
      >
        <FormattedMessage id="relative.add" />
      </Button>
      <RelativeGroups treeId={tree.id} personId={personId} onChoose={onChoose} />
    </>
  );
}
