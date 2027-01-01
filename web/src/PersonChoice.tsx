import { useEffect, useState } from "react";
import { Button, Input, Label, SearchField } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { MainName } from "./MainName";
import { filterWaitInMilliseconds, formsOf, type ListedPerson, usePeople } from "./people";
import { PeopleRows } from "./PeopleRows";
import { ReadingProblem } from "./ReadingProblem";
import "./people.css";

interface Props {
  treeId: string;
  /** The person from whom the form was opened. They are not in the list. */
  exceptId: string;
  value: ListedPerson | null;
  onChange: (person: ListedPerson | null) => void;
}

/** Lets the user find someone who is already in the tree by the start of a name (GEN-051), and choose them. */
export function PersonChoice({ treeId, exceptId, value, onChange }: Props) {
  // The pressed row or button goes away after a choice, so then the focus needs a new place.
  const [wasChosen, setWasChosen] = useState(false);

  if (value === null) {
    return (
      <Finder
        treeId={treeId}
        exceptId={exceptId}
        startsWithFocus={wasChosen}
        onChoose={(person) => {
          setWasChosen(true);
          onChange(person);
        }}
      />
    );
  }
  return (
    <div className="person-choice">
      <div className="react-aria-Label">
        <FormattedMessage id="relative.inTree" />
      </div>
      <p className="chosen-person">
        <MainName forms={formsOf(value)} />
      </p>
      <Button
        autoFocus={wasChosen}
        onPress={() => {
          setWasChosen(true);
          onChange(null);
        }}
      >
        <FormattedMessage id="relative.chooseOther" />
      </Button>
    </div>
  );
}

interface FinderProps {
  treeId: string;
  exceptId: string;
  startsWithFocus: boolean;
  onChoose: (person: ListedPerson) => void;
}

function Finder({ treeId, exceptId, startsWithFocus, onChoose }: FinderProps) {
  const [typed, setTyped] = useState("");
  const [nameStart, setNameStart] = useState("");
  const list = usePeople(treeId, nameStart);
  const people = list.data?.filter(({ id }) => id !== exceptId);

  useEffect(() => {
    const timer = setTimeout(() => {
      setNameStart(typed.trim());
    }, filterWaitInMilliseconds);
    return () => {
      clearTimeout(timer);
    };
  }, [typed]);

  return (
    <div className="person-choice">
      <SearchField
        value={typed}
        onChange={setTyped}
        // Without this, "Enter" would send the whole form.
        onSubmit={(text) => {
          setNameStart(text.trim());
        }}
        autoFocus={startsWithFocus}
      >
        <Label>
          <FormattedMessage id="people.find" />
        </Label>
        {/* The name can be in another language than the page. An empty field follows the page (MAP-012). */}
        <Input dir={typed === "" ? undefined : "auto"} autoComplete="off" />
      </SearchField>
      {/* A screen reader reads each change in this element aloud, so the element itself always stays on the page. */}
      <p aria-live="polite" className="people-state">
        {list.isPending && <FormattedMessage id="reading.waiting" />}
        {people?.length === 0 && <FormattedMessage id={nameStart === "" ? "relative.nobodyElse" : "people.noneFound"} />}
      </p>
      {people === undefined && list.isError && <ReadingProblem onTryAgain={() => void list.refetch()} />}
      {people !== undefined && people.length > 0 && (
        // A new key for each filter, so that the list starts from its first row again.
        <PeopleRows key={nameStart} people={people} list={list} onChoose={onChoose} />
      )}
    </div>
  );
}
