import { type ReactNode, useEffect, useEffectEvent, useState } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import type { components } from "./api.gen";
import { MainName } from "./MainName";
import { formsOf, kindMessageIds, mainForms, type NameForm } from "./people";
import { type Restored, useRestorePerson } from "./restoration";
import { restoreTexts, TreeProblemText } from "./TreeProblemText";
import type { Tree } from "./trees";

/** Long enough to read the message and to reach its button. Later, the list of deleted people does the same. */
const visibleInMilliseconds = 10_000;

// It keeps the name, the mark and the reason apart for a screen reader.
const space = " ";

/** The rules that a link can break when a person comes back. Here the user can't choose another kind, as in a form. */
const reasonMessageIds: Partial<Record<components["schemas"]["ErrorCode"], string>> = {
  parentage_exists: "relative.parentageExists",
  own_ancestor: "relative.ownAncestor",
  third_birth_parent: "restoration.thirdBirthParent",
  third_genetic_parent: "restoration.thirdGeneticParent",
  second_birth_mother: "restoration.secondBirthMother",
  second_birth_father: "restoration.secondBirthFather",
};

interface DeletedProps {
  treeId: string;
  personId: string;
  /** The main name of the deleted person. */
  forms: NameForm[];
  onRestored: (restored: Restored) => void;
  onTimeUp: () => void;
}

/** Says for some seconds that a person was deleted, and takes it back with one press (GEN-026). */
export function DeletedNotice({ treeId, personId, forms, onRestored, onTimeUp }: DeletedProps) {
  const restore = useRestorePerson(treeId);
  const [hasMouse, setHasMouse] = useState(false);
  const [hasFocus, setHasFocus] = useState(false);
  const isSent = restore.isPending || restore.isSuccess;
  const stays = hasMouse || hasFocus || isSent;
  const problem = restore.error?.problem;

  const timeUp = useEffectEvent(onTimeUp);
  useEffect(() => {
    if (stays) return;
    const timer = setTimeout(() => {
      timeUp();
    }, visibleInMilliseconds);
    return () => {
      clearTimeout(timer);
    };
  }, [stays]);

  return (
    <div
      className="tree-notice"
      onPointerEnter={() => {
        setHasMouse(true);
      }}
      onPointerLeave={() => {
        setHasMouse(false);
      }}
      onFocus={() => {
        setHasFocus(true);
      }}
      onBlur={(event) => {
        // When the user goes to another window, the button is still the active element here.
        setHasFocus(event.currentTarget.contains(document.activeElement));
      }}
    >
      <p>
        <FormattedMessage id="restoration.deleted" values={{ name: <MainName key="name" forms={forms} /> }} />
      </p>
      {problem !== undefined && problem !== "changed" && <TreeProblemText problem={problem} texts={restoreTexts} />}
      <Button
        onPress={() => {
          if (!isSent) restore.mutate(personId, { onSuccess: onRestored });
        }}
      >
        <FormattedMessage id="restoration.restore" />
      </Button>
    </div>
  );
}

interface LostLinksProps {
  tree: Tree;
  restored: Restored;
  onClose: () => void;
}

/** Names the links that did not come back with a person, and why (GEN-026). They are gone, so it stays until it is closed. */
export function LostLinksNotice({ tree, restored: { person, lostLinks }, onClose }: LostLinksProps) {
  return (
    <div className="tree-notice" role="alert">
      <p>
        <FormattedMessage
          id="restoration.lostLinks"
          values={{ name: <MainName key="name" forms={mainForms(person, tree)} /> }}
        />
      </p>
      {/* It comes before the list, so that it is visible also when the list is long. */}
      <Button onPress={onClose}>
        <FormattedMessage id="view.closePanel" />
      </Button>
      <ul>
        {lostLinks.map(({ parentage, person: other, reason }) => (
          <li key={parentage.id}>
            <FormattedMessage
              id={parentage.childId === person.id ? "link.parent" : "link.child"}
              values={{ person: <MainName key="person" forms={formsOf(other)} /> }}
            />
            {/* Birth is the normal kind, so it has no text, as in the panel. */}
            {parentage.kind !== "birth" && <Mark id={kindMessageIds[parentage.kind]} />}
            <Mark id={reasonMessageIds[reason] ?? "restoration.otherReason"} />
          </li>
        ))}
      </ul>
    </div>
  );
}

function Mark({ id }: { id: string }): ReactNode {
  return (
    <>
      {space}
      <span className="relative-mark">
        <FormattedMessage id={id} />
      </span>
    </>
  );
}
