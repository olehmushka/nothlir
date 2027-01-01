import { type SubmitEvent, useRef, useState } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";
import { useLocation, useNavigate, useParams } from "react-router";

import { NameFields } from "./NameFields";
import { emptyForm, formsToSend, type NameValues } from "./nameValues";
import { NotFoundPage } from "./NotFoundPage";
import { type SexValue, useAddPerson } from "./people";
import { ReadingProblem } from "./ReadingProblem";
import { SexField } from "./SexField";
import { centreName, isForFirstPerson } from "./treeAddress";
import { TreeProblemText } from "./TreeProblemText";
import { type Tree, useTree } from "./trees";
import "./trees.css";

export function NewPersonPage() {
  const { treeId = "" } = useParams();
  // The tree says in which languages the form offers the name (TRE-009).
  const { data: tree, error, refetch } = useTree(treeId);

  if (tree !== undefined) {
    return (
      <>
        <h1>
          <FormattedMessage id="person.add" />
        </h1>
        <NewPersonForm key={tree.id} tree={tree} />
      </>
    );
  }
  if (error === null) {
    return (
      <p>
        <FormattedMessage id="reading.waiting" />
      </p>
    );
  }
  // An address with a part that is not an ID at all is a bad request.
  if (error.problem === "notFound" || error.problem === "badRequest") {
    return <NotFoundPage />;
  }
  return <ReadingProblem onTryAgain={() => void refetch()} />;
}

function NewPersonForm({ tree }: { tree: Tree }) {
  const intl = useIntl();
  const navigate = useNavigate();
  const location = useLocation();
  const add = useAddPerson(tree.id);
  // A newer tree from the server does not change the form while the user types.
  const [name, setName] = useState<NameValues>(() => ({
    forms: [tree.mainLanguage, tree.secondLanguage].filter((code) => code !== undefined).map(emptyForm),
    chosenOriginal: null,
  }));
  const [sex, setSex] = useState<SexValue | null>(null);
  // A second press must not add the person twice. The state of the request reaches the page a moment after the press, and
  // the form is still there for a moment after the answer, so the form remembers by itself that it has sent the person.
  const isSent = useRef(false);
  const problem = add.error?.problem;

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (isSent.current) {
      return;
    }
    isSent.current = true;
    const forms = formsToSend(name);
    add.mutate(
      { names: forms.length === 0 ? [] : [{ type: "birth", forms }], ...(sex !== null && { sex }) },
      {
        // "replace" means that the button "back" of the browser does not go to this form again.
        onSuccess: ({ id }) =>
          void navigate(
            isForFirstPerson(location.state) ? `/trees/${tree.id}?${centreName}=${id}` : `/trees/${tree.id}/people/${id}`,
            { replace: true },
          ),
        onError: () => {
          isSent.current = false;
        },
      },
    );
  }

  return (
    <form className="tree-form" onSubmit={submit}>
      {/* The relation to another person comes here in E003. */}
      <h2>
        <FormattedMessage id="name.birth" />
      </h2>
      <NameFields
        values={name}
        onChange={setName}
        surnameLabel={intl.formatMessage({ id: "name.surnameAtBirth" })}
      />
      <SexField value={sex} onChange={setSex} />
      {problem !== undefined && problem !== "changed" && <TreeProblemText problem={problem} />}
      <Button type="submit" className="react-aria-Button main-button">
        <FormattedMessage id="person.add" />
      </Button>
    </form>
  );
}
