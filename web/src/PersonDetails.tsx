import { Fragment, type ReactNode, useId, useState } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { DeleteNameDialog } from "./DeleteNameDialog";
import { NameEditor } from "./NameEditor";
import { NameForms } from "./NameForms";
import { NameText } from "./NameText";
import { NewerValue } from "./NewerValue";
import {
  mainForms,
  type Name,
  type Person,
  sexMessageIds,
  shownForm,
  typeMessageIds,
  useChooseMainName,
} from "./people";
import { SexEditor } from "./SexEditor";
import { personButtonTexts, TreeProblemText } from "./TreeProblemText";
import type { Tree } from "./trees";
import "./person.css";

/** What the user changes now: a name that is there, a new name or the sex. */
type Editing = Name | "newName" | "sex";

const keyOf = (editing: Editing) => (typeof editing === "string" ? editing : editing.id);

// It also keeps two names apart for a screen reader.
const space = " ";

/** Shows a person, and lets the user change one thing at a time. */
export function PersonDetails({ person, tree }: { person: Person; tree: Tree }) {
  const [editing, setEditing] = useState<Editing | null>(null);
  const [deleting, setDeleting] = useState<Name | null>(null);
  // The button that opened a form is not there while the form is open. Afterwards it gets the focus back.
  const [lastEdited, setLastEdited] = useState<string | null>(null);
  const [deletions, setDeletions] = useState(0);
  const choose = useChooseMainName({ treeId: tree.id, personId: person.id });

  // Another window can delete the name that the user is changing. The form stays, so nothing that they typed is lost.
  const edited = editing === null || typeof editing === "string" ? undefined : editing;
  const isGone = edited !== undefined && !person.names.some(({ id }) => id === edited.id);
  const names = isGone ? [...person.names, edited] : person.names;

  function edit(next: Editing) {
    choose.reset();
    setEditing(next);
  }

  function close() {
    setLastEdited(editing && keyOf(editing));
    setEditing(null);
  }

  const chosen = choose.variables?.nameId;
  const problem = choose.error?.problem;
  const mainName = person.names.find(({ id }) => id === person.mainNameId);
  const mainForm = mainName && shownForm(mainName, tree);
  let mainNameProblem: ReactNode = null;
  // When another window chose the same name, the user has what they wanted.
  if (problem === "changed" && mainForm !== undefined && mainName?.id !== chosen) {
    mainNameProblem = (
      <NewerValue
        text={
          <FormattedMessage
            id="name.mainChanged"
            values={{
              name: (
                <NameText key="name" language={mainForm.language}>
                  {mainForm.fullName}
                </NameText>
              ),
            }}
          />
        }
        onTake={choose.reset}
      />
    );
  } else if (problem !== undefined && problem !== "changed") {
    mainNameProblem = <TreeProblemText problem={problem} texts={personButtonTexts} />;
  }

  return (
    <>
      <h1 className="person-heading">
        <MainName person={person} tree={tree} />
      </h1>
      {names.map((name) => (
        <Section key={name.id} heading={<FormattedMessage id={typeMessageIds[name.type]} />}>
          {edited?.id === name.id ? (
            <NameEditor tree={tree} person={person} name={edited} onClose={close} />
          ) : (
            <>
              {/* A screen reader reads each change in this element aloud, so the element itself always stays on the page. */}
              <p aria-live="polite" className="main-name">
                {names.length > 1 && name.id === person.mainNameId && <FormattedMessage id="name.main" />}
              </p>
              <NameForms forms={name.forms} />
              {name.id === chosen && mainNameProblem}
              {editing === null && (
                <div className="button-row">
                  <Button
                    autoFocus={lastEdited === name.id}
                    onPress={() => {
                      edit(name);
                    }}
                  >
                    <FormattedMessage id="person.change" />
                  </Button>
                  {name.id !== person.mainNameId && (
                    <Button
                      onPress={() => {
                        if (!choose.isPending) {
                          choose.mutate({ seen: person, nameId: name.id });
                        }
                      }}
                    >
                      <FormattedMessage id="name.makeMain" />
                    </Button>
                  )}
                  <Button
                    onPress={() => {
                      setDeleting(name);
                    }}
                  >
                    <FormattedMessage id="person.delete" />
                  </Button>
                </div>
              )}
            </>
          )}
        </Section>
      ))}
      {!names.some(({ id }) => id === chosen) && mainNameProblem}
      {editing === "newName" && (
        <Section heading={<FormattedMessage id="name.add" />}>
          <NameEditor tree={tree} person={person} name={null} onClose={close} />
        </Section>
      )}
      {editing === null && (
        // After a name is deleted, its buttons are gone. A new key makes this button take the focus.
        <Button
          key={deletions}
          className="react-aria-Button add-name"
          autoFocus={lastEdited === "newName"}
          onPress={() => {
            edit("newName");
          }}
        >
          <FormattedMessage id="name.add" />
        </Button>
      )}
      <Section heading={<FormattedMessage id="sex.heading" />}>
        {editing === "sex" ? (
          <SexEditor treeId={tree.id} person={person} onClose={close} />
        ) : (
          <>
            <p>
              <FormattedMessage id={person.sex === undefined ? "sex.unknown" : sexMessageIds[person.sex.value]} />
            </p>
            {editing === null && (
              <Button
                autoFocus={lastEdited === "sex"}
                onPress={() => {
                  edit("sex");
                }}
              >
                <FormattedMessage id="person.change" />
              </Button>
            )}
          </>
        )}
      </Section>
      {deleting !== null && (
        <DeleteNameDialog
          tree={tree}
          personId={person.id}
          name={deleting}
          onDeleted={() => {
            setDeleting(null);
            setLastEdited("newName");
            setDeletions(deletions + 1);
          }}
          onClose={() => {
            setDeleting(null);
          }}
        />
      )}
    </>
  );
}

function MainName({ person, tree }: { person: Person; tree: Tree }) {
  const forms = mainForms(person, tree);
  if (forms.length === 0) {
    return <FormattedMessage id="name.unknown" />;
  }
  return forms.map(({ language, fullName }, index) => (
    // Both forms can be in the same language, when the original takes the place of a missing one.
    <Fragment key={index}>
      {index > 0 && space}
      <NameText language={language}>{fullName}</NameText>
    </Fragment>
  ));
}

/** A part of the page with the name of its heading, so that a screen reader says what a button in it changes. */
function Section({ heading, children }: { heading: ReactNode; children: ReactNode }) {
  const id = useId();
  return (
    <section className="person-section" aria-labelledby={id}>
      <h2 id={id}>{heading}</h2>
      {children}
    </section>
  );
}
