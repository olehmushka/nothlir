import { type SubmitEvent, useRef, useState } from "react";
import { Label, RadioGroup } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { Choice } from "./Choice";
import { FormButtons } from "./FormButtons";
import { NameFields } from "./NameFields";
import { NameForms } from "./NameForms";
import { emptyForm, formsToSend, type NameValues, valuesOfName } from "./nameValues";
import { NewerValue } from "./NewerValue";
import { type Name, type Person, typeMessageIds, useSaveName } from "./people";
import { personFormTexts, TreeProblemText } from "./TreeProblemText";
import type { Tree } from "./trees";
import "./trees.css";

type NameType = Name["type"];

const types = ["birth", "married", "religious"] as const;

const surnameMessageIds = {
  birth: "name.surnameAtBirth",
  married: "name.surnameAfterMarriage",
  religious: "name.surname",
} as const;

interface Props {
  tree: Tree;
  person: Person;
  /** The name to change. It is null for a new name. */
  name: Name | null;
  /** The form holds something now that is not saved. */
  onTyped: () => void;
  onClose: () => void;
}

/** The form that adds a name to a person, or changes one. */
export function NameEditor({ tree, person, name, onTyped, onClose }: Props) {
  const intl = useIntl();
  const save = useSaveName({ treeId: tree.id, personId: person.id });
  // While the user types, a newer name from the server does not change the form or the version (MAP-009).
  const [seen, setSeen] = useState(name);
  const [values, setValues] = useState<{ type: NameType; name: NameValues }>(() =>
    name === null ? newName(tree, person) : { type: name.type, name: valuesOfName(name) },
  );
  // The answer comes later than the press, and the form must know then what it holds.
  const typed = useRef(values);
  // A second press must not add the name twice, and the state of the request reaches the page a moment after the press.
  const isSent = useRef(false);
  const problem = save.error?.problem;
  const newer = save.error?.newer;

  function edit(next: Partial<typeof values>) {
    typed.current = { ...typed.current, ...next };
    setValues(typed.current);
    onTyped();
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (isSent.current) {
      return;
    }
    isSent.current = true;
    save.mutate(
      { seen, values: { type: values.type, forms: formsToSend(values.name) } },
      {
        onSuccess: ({ names }) => {
          if (typed.current === values) {
            onClose();
          } else {
            // What the user typed after they pressed the button is not saved yet, so it stays. A new name is the last one.
            setSeen(names.find(({ id }) => id === seen?.id) ?? names.at(-1) ?? null);
          }
        },
        onError: ({ newer }) => {
          if (newer !== undefined) {
            // The page shows the newer name now, so the next save may replace it.
            setSeen(newer);
          }
        },
        onSettled: () => {
          isSent.current = false;
        },
      },
    );
  }

  return (
    <form className="tree-form" onSubmit={submit}>
      <RadioGroup
        value={values.type}
        onChange={(next) => {
          edit({ type: types.find((type) => type === next) });
        }}
      >
        <Label>
          <FormattedMessage id="name.type" />
        </Label>
        {types.map((type) => (
          <Choice key={type} value={type}>
            <FormattedMessage id={typeMessageIds[type]} />
          </Choice>
        ))}
      </RadioGroup>
      <NameFields
        values={values.name}
        onChange={(next) => {
          edit({ name: next });
        }}
        surnameLabel={intl.formatMessage({ id: surnameMessageIds[values.type] })}
        canRemoveForms
      />
      {newer !== undefined && (
        <NewerValue text={<FormattedMessage id="name.changed" />} onTake={onClose}>
          <p>
            <FormattedMessage id={typeMessageIds[newer.type]} />
          </p>
          <NameForms forms={newer.forms} />
        </NewerValue>
      )}
      {problem !== undefined && problem !== "changed" && <TreeProblemText problem={problem} texts={personFormTexts} />}
      <FormButtons onCancel={onClose} />
    </form>
  );
}

/** A person has the surname at birth first, and then other names (GEN-041). The user can choose another type. */
function newName({ mainLanguage, secondLanguage }: Tree, { names }: Person): { type: NameType; name: NameValues } {
  return {
    type: names.some(({ type }) => type === "birth") ? "married" : "birth",
    name: {
      forms: [mainLanguage, secondLanguage].filter((code) => code !== undefined).map(emptyForm),
      chosenOriginal: null,
    },
  };
}
