import { type Ref, useCallback, useRef, useState } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { DeletePersonDialog } from "./DeletePersonDialog";
import { FirstPersonChoice } from "./FirstPersonChoice";
import { MainName } from "./MainName";
import { mainForms, type NameForm, usePerson } from "./people";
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
  /** Shows the tree without this person. It gets their main name, and the IDs of the people who had a link to them. */
  onDeleted: (forms: NameForm[], relativeIds: string[]) => Promise<void>;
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
  onDeleted,
}: Omit<Props, "ref" | "onClose">) {
  const { data: person, error, refetch } = usePerson(tree.id, personId);
  const [isDeleting, setIsDeleting] = useState(false);
  const addButton = useRef<HTMLButtonElement>(null);
  // Two forms can be open at once, so closing one of them must not hide that the other one holds something.
  const unsaved = useRef({ details: false, links: false });
  const tellTyped = useCallback(
    (part: "details" | "links", hasTyped: boolean) => {
      unsaved.current[part] = hasTyped;
      onTyped(unsaved.current.details || unsaved.current.links);
    },
    [onTyped],
  );
  const onDetailsTyped = useCallback(
    (hasTyped: boolean) => {
      tellTyped("details", hasTyped);
    },
    [tellTyped],
  );
  const onLinksTyped = useCallback(
    (hasTyped: boolean) => {
      tellTyped("links", hasTyped);
    },
    [tellTyped],
  );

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
      <PersonDetails person={person} tree={tree} onTyped={onDetailsTyped} />
      <Button
        ref={addButton}
        className="react-aria-Button add-relative"
        onPress={() => {
          onOpenForm("any");
        }}
      >
        <FormattedMessage id="relative.add" />
      </Button>
      <RelativeGroups
        treeId={tree.id}
        personId={personId}
        onChoose={onChoose}
        onTyped={onLinksTyped}
        afterDeletion={addButton}
      />
      <Button
        className="react-aria-Button delete-person"
        onPress={() => {
          setIsDeleting(true);
        }}
      >
        <FormattedMessage id="deletion.ask" />
      </Button>
      {isDeleting && (
        <DeletePersonDialog
          tree={tree}
          person={person}
          onDeleted={(relativeIds) => onDeleted(mainForms(person, tree), relativeIds)}
          onClose={() => {
            setIsDeleting(false);
          }}
        />
      )}
    </>
  );
}
