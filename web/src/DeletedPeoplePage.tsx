import { useId } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";
import { useNavigate, useParams } from "react-router";

import type { components } from "./api.gen";
import { MainName } from "./MainName";
import { NotFoundPage } from "./NotFoundPage";
import { formsOf } from "./people";
import { ReadingProblem } from "./ReadingProblem";
import { type Restored, restoredState, useDeletedPeople, useRestorePerson } from "./restoration";
import { centreName, chosenName } from "./treeAddress";
import { restoreTexts, TreeProblemText } from "./TreeProblemText";
import { useTree } from "./trees";
import "./people.css";

/** The list of deleted people (GEN-026). It is under the tab People. */
export function DeletedPeoplePage() {
  const { treeId = "" } = useParams();
  const { data: tree, error, refetch } = useTree(treeId);

  if (tree !== undefined) {
    return <DeletedPeople key={tree.id} treeId={tree.id} />;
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

function DeletedPeople({ treeId }: { treeId: string }) {
  const navigate = useNavigate();
  const list = useDeletedPeople(treeId);
  const people = list.data;
  const restore = useRestorePerson(treeId);
  const problem = restore.error?.problem;

  function showInTree(restored: Restored) {
    const { id } = restored.person;
    const address = new URLSearchParams({ [centreName]: id, [chosenName]: id });
    void navigate(`/trees/${treeId}?${address.toString()}`, {
      state: restored.lostLinks.length === 0 ? null : restoredState(restored),
    });
  }

  return (
    <>
      <h1>
        <FormattedMessage id="restoration.heading" />
      </h1>
      {/* The pressed button can be far down in a long list, so this stays on the screen. */}
      {problem !== undefined && problem !== "changed" && (
        <div className="restoration-problem">
          <TreeProblemText problem={problem} texts={restoreTexts} />
        </div>
      )}
      {/* A screen reader reads each change in this element aloud, so the element itself always stays on the page. */}
      <p aria-live="polite" className="people-state">
        {list.isPending && <FormattedMessage id="reading.waiting" />}
        {people?.length === 0 && <FormattedMessage id="restoration.nobody" />}
      </p>
      {people === undefined && list.isError && <ReadingProblem onTryAgain={() => void list.refetch()} />}
      {people !== undefined && people.length > 0 && (
        <ul className="deleted-people">
          {people.map((deleted) => (
            <DeletedRow
              key={deleted.person.id}
              deleted={deleted}
              onRestore={() => {
                if (!restore.isPending) restore.mutate(deleted.person.id, { onSuccess: showInTree });
              }}
            />
          ))}
        </ul>
      )}
      {list.isFetchNextPageError && <ReadingProblem onTryAgain={() => void list.fetchNextPage()} />}
      {list.hasNextPage && !list.isFetchNextPageError && (
        <Button
          onPress={() => {
            if (!list.isFetchingNextPage) void list.fetchNextPage();
          }}
        >
          <FormattedMessage id={list.isFetchingNextPage ? "reading.waiting" : "restoration.showMore"} />
        </Button>
      )}
    </>
  );
}

interface RowProps {
  deleted: components["schemas"]["DeletedPerson"];
  onRestore: () => void;
}

// It keeps the name and the day apart for a screen reader.
const space = " ";

function DeletedRow({ deleted: { person, deletedAt }, onRestore }: RowProps) {
  const id = useId();
  const nameId = `${id}name`;
  const buttonId = `${id}button`;
  return (
    <li>
      <div>
        <span id={nameId}>
          <MainName forms={formsOf(person)} />
        </span>
        {space}
        <span className="deletion-day">
          <FormattedMessage id="restoration.day" values={{ day: new Date(deletedAt) }} />
        </span>
      </div>
      {/* Each row has such a button, so a screen reader also reads the name. */}
      <Button id={buttonId} aria-labelledby={`${buttonId} ${nameId}`} onPress={onRestore}>
        <FormattedMessage id="restoration.restore" />
      </Button>
    </li>
  );
}
