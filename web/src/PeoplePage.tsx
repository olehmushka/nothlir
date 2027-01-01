import { useCallback, useEffect, useState } from "react";
import { Input, Label, SearchField } from "react-aria-components";
import { FormattedMessage } from "react-intl";
import { Link, useParams, useSearchParams } from "react-router";

import { AddFirstPerson } from "./AddFirstPerson";
import { NotFoundPage } from "./NotFoundPage";
import { filterWaitInMilliseconds, usePeople } from "./people";
import { PeopleRows } from "./PeopleRows";
import { ReadingProblem } from "./ReadingProblem";
import { type Tree, useTree } from "./trees";
import "./people.css";

/** The part of the address with the filter. */
const filterName = "name";

export function PeoplePage() {
  const { treeId = "" } = useParams();
  const { data: tree, error, refetch } = useTree(treeId);

  if (tree !== undefined) {
    return <People key={tree.id} tree={tree} />;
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

function People({ tree }: { tree: Tree }) {
  const { nameStart, typed, setTyped } = useFilterInAddress();
  const list = usePeople(tree.id, nameStart);
  const people = list.data;
  const addressOf = useCallback((personId: string) => `/trees/${tree.id}/people/${personId}`, [tree.id]);
  const isEmptyTree = people?.length === 0 && nameStart === "";

  return (
    <>
      <h1>
        <FormattedMessage id="people.heading" />
      </h1>
      <p className="people-links">
        {!isEmptyTree && (
          <Link to={`/trees/${tree.id}/people/new`}>
            <FormattedMessage id="person.add" />
          </Link>
        )}
        {/* An empty tree can have deleted people too. */}
        <Link to={`/trees/${tree.id}/people/deleted`}>
          <FormattedMessage id="restoration.heading" />
        </Link>
      </p>
      {!isEmptyTree && (
        <SearchField className="react-aria-SearchField people-filter" value={typed} onChange={setTyped}>
          <Label>
            <FormattedMessage id="people.find" />
          </Label>
          {/* The name can be in another language than the page. An empty field follows the page (MAP-012). */}
          <Input dir={typed === "" ? undefined : "auto"} autoComplete="off" />
        </SearchField>
      )}
      {/* A screen reader reads each change in this element aloud, so the element itself always stays on the page. */}
      <p aria-live="polite" className="people-state">
        {list.isPending && <FormattedMessage id="reading.waiting" />}
        {people?.length === 0 && <FormattedMessage id={isEmptyTree ? "people.none" : "people.noneFound"} />}
      </p>
      {isEmptyTree && <AddFirstPerson treeId={tree.id} />}
      {people === undefined && list.isError && <ReadingProblem onTryAgain={() => void list.refetch()} />}
      {people !== undefined && people.length > 0 && (
        // A new key for each filter, so that the list starts from its first row again.
        <PeopleRows key={nameStart} addressOf={addressOf} people={people} list={list} />
      )}
    </>
  );
}

/** Keeps the filter in the address, a moment after the last typed letter. */
function useFilterInAddress() {
  const [address, setAddress] = useSearchParams();
  const nameStart = (address.get(filterName) ?? "").trim();
  const [typed, setTyped] = useState(nameStart);
  const next = typed.trim();

  useEffect(() => {
    if (next === nameStart) {
      return;
    }
    const timer = setTimeout(() => {
      // "replace" means that the button "back" of the browser does not go through every filter.
      setAddress(next === "" ? {} : { [filterName]: next }, { replace: true });
    }, filterWaitInMilliseconds);
    return () => {
      clearTimeout(timer);
    };
  }, [next, nameStart, setAddress]);

  return { nameStart, typed, setTyped };
}
