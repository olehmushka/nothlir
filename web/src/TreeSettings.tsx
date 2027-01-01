import { type SubmitEvent, useState } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { useLanguage } from "./LanguageContext";
import { nameOfLanguage } from "./nameLanguages";
import { NameText } from "./NameText";
import { TreeFields } from "./TreeFields";
import { TreeProblemText } from "./TreeProblemText";
import { type Tree, type TreeValues, useChangeTree, valuesOf } from "./trees";
import "./trees.css";

interface Editing {
  /** The tree that the user saw when they began. The server compares its version with the current one (MAP-009). */
  seen: Tree;
  /** Only the values that the user changed. The form takes the others from the tree that the user saw. */
  changes: Partial<TreeValues>;
}

export function TreeSettings({ tree }: { tree: Tree }) {
  const change = useChangeTree();
  const [editing, setEditing] = useState<Editing | null>(null);
  // While the user types, a newer tree from the server does not change the form or the version.
  const { seen, changes } = editing ?? { seen: tree, changes: {} };
  const values = { ...valuesOf(seen), ...changes };
  const problem = change.error?.problem;
  const newer = change.error?.newer;

  function edit(next: Partial<TreeValues>) {
    setEditing((current) => ({ seen: current?.seen ?? tree, changes: { ...current?.changes, ...next } }));
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (change.isPending) {
      return;
    }
    change.mutate(
      { seen, values },
      {
        onSuccess: (saved) => {
          // What the user typed after they pressed the button is not saved yet, so it stays.
          setEditing((current) =>
            current === null || current.changes === editing?.changes ? null : { ...current, seen: saved },
          );
        },
        onError: (error) => {
          const { newer } = error;
          if (newer !== undefined) {
            // The page shows the newer values now, so the next save may replace them.
            setEditing((current) => ({ seen: newer, changes: current?.changes ?? {} }));
          }
        },
      },
    );
  }

  function takeNewer() {
    setEditing(null);
    change.reset();
  }

  return (
    <form className="tree-form" onSubmit={submit}>
      <h2>
        <FormattedMessage id="tree.settings" />
      </h2>
      <TreeFields values={values} onChange={edit} problem={problem} />
      {newer !== undefined && <NewerValues tree={newer} onTake={takeNewer} />}
      {problem !== undefined && problem !== "changed" && <TreeProblemText problem={problem} />}
      <Button type="submit" className="react-aria-Button main-button">
        <FormattedMessage id="tree.save" />
      </Button>
      {/* A screen reader reads each change in this element aloud, so the element itself always stays on the page. */}
      <p aria-live="polite">{change.isSuccess && editing === null && <FormattedMessage id="tree.saved" />}</p>
    </form>
  );
}

function NewerValues({ tree, onTake }: { tree: Tree; onTake: () => void }) {
  const { language } = useLanguage();
  const { name, mainLanguage, secondLanguage } = valuesOf(tree);

  return (
    <div role="alert" className="newer-values">
      <p className="problem">
        <FormattedMessage id="tree.changed" />
      </p>
      <dl>
        <dt>
          <FormattedMessage id="tree.name" />
        </dt>
        <dd>
          <NameText>{name}</NameText>
        </dd>
        <dt>
          <FormattedMessage id="tree.mainLanguage" />
        </dt>
        <dd>{nameOfLanguage(language.code, mainLanguage)}</dd>
        <dt>
          <FormattedMessage id="tree.secondLanguage" />
        </dt>
        <dd>
          {secondLanguage === null ? (
            <FormattedMessage id="tree.noSecondLanguage" />
          ) : (
            nameOfLanguage(language.code, secondLanguage)
          )}
        </dd>
      </dl>
      <Button onPress={onTake}>
        <FormattedMessage id="tree.useNewer" />
      </Button>
    </div>
  );
}
