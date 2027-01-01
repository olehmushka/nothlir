import { type SubmitEvent, useState } from "react";
import { FormattedMessage } from "react-intl";

import { FormButtons } from "./FormButtons";
import { NewerValue } from "./NewerValue";
import { type Person, sexMessageIds, type SexValue, useChangeSex } from "./people";
import { SexField } from "./SexField";
import { personFormTexts, TreeProblemText } from "./TreeProblemText";
import "./trees.css";

interface Props {
  treeId: string;
  person: Person;
  /** The form holds something now that is not saved. */
  onTyped: () => void;
  onClose: () => void;
}

export function SexEditor({ treeId, person, onTyped, onClose }: Props) {
  const change = useChangeSex({ treeId, personId: person.id });
  // A newer sex from the server does not change the form or the version (MAP-009).
  const [seen, setSeen] = useState(person.sex);
  const [value, setValue] = useState<SexValue | null>(seen?.value ?? null);
  const problem = change.error?.problem;
  const newer = change.error?.newer;

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (change.isPending) {
      return;
    }
    change.mutate(
      { seen, value },
      {
        onSuccess: onClose,
        onError: ({ problem, newer }) => {
          if (problem === "changed") {
            // The page shows the newer sex now, so the next save may replace it.
            setSeen(newer);
          }
        },
      },
    );
  }

  return (
    <form className="tree-form" onSubmit={submit}>
      <SexField
        value={value}
        onChange={(next) => {
          setValue(next);
          onTyped();
        }}
      />
      {problem === "changed" && (
        <NewerValue text={<FormattedMessage id="sex.changed" />} onTake={onClose}>
          <p>
            <FormattedMessage id={newer === undefined ? "sex.unknown" : sexMessageIds[newer.value]} />
          </p>
        </NewerValue>
      )}
      {problem !== undefined && problem !== "changed" && <TreeProblemText problem={problem} texts={personFormTexts} />}
      <FormButtons onCancel={onClose} />
    </form>
  );
}
