import { type SubmitEvent, useState } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";
import { useNavigate } from "react-router";

import { firstMainLanguage, firstSecondLanguage } from "./nameLanguages";
import { TreeFields } from "./TreeFields";
import { TreeProblemText } from "./TreeProblemText";
import { type TreeValues, useCreateTree } from "./trees";
import "./trees.css";

export function NewTreePage() {
  const navigate = useNavigate();
  const create = useCreateTree();
  const [values, setValues] = useState<TreeValues>({
    name: "",
    mainLanguage: firstMainLanguage,
    secondLanguage: firstSecondLanguage,
  });
  const problem = create.error?.problem;

  function submit(event: SubmitEvent) {
    event.preventDefault();
    // A second press must not create a second tree.
    if (create.isPending) {
      return;
    }
    create.mutate(values, {
      // "replace" means that the button "back" of the browser does not go to this form again.
      onSuccess: ({ id }) => void navigate(`/trees/${id}`, { replace: true }),
    });
  }

  return (
    <>
      <h1>
        <FormattedMessage id="trees.create" />
      </h1>
      <form className="tree-form" onSubmit={submit}>
        <TreeFields
          values={values}
          onChange={(change) => {
            setValues((current) => ({ ...current, ...change }));
          }}
          problem={problem}
        />
        {problem !== undefined && problem !== "changed" && <TreeProblemText problem={problem} />}
        <Button type="submit" className="react-aria-Button main-button">
          <FormattedMessage id="trees.create" />
        </Button>
      </form>
    </>
  );
}
