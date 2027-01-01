import { useCallback, useEffect, useEffectEvent, useRef, useState } from "react";
import { FormattedMessage } from "react-intl";
import { Link, useParams, useSearchParams } from "react-router";

import { AddFirstPerson } from "./AddFirstPerson";
import { DiscardDialog } from "./DiscardDialog";
import { NotFoundPage } from "./NotFoundPage";
import { cardId } from "./PersonCard";
import { PersonPanel } from "./PersonPanel";
import { ReadingProblem } from "./ReadingProblem";
import { centreName, chosenName } from "./treeAddress";
import { TreePicture } from "./TreePicture";
import { type Tree, useTree } from "./trees";
import { useFirstPerson, useTreeView } from "./treeView";
import "./tree.css";

/** The main page of a tree (KIN-026). The line with its name and tabs is in the frame. */
export function TreePage() {
  const { treeId = "" } = useParams();
  const { data: tree, error, refetch } = useTree(treeId);

  if (tree !== undefined) {
    return <TreeWithPanel key={tree.id} tree={tree} />;
  }
  if (error === null) {
    return <Waiting />;
  }
  // An address whose last part is not an ID at all is a bad request.
  if (error.problem === "notFound" || error.problem === "badRequest") {
    return <NotFoundPage />;
  }
  return <ReadingProblem onTryAgain={() => void refetch()} />;
}

/** The tree, and next to it the panel with the chosen person (KIN-027). The address holds who is chosen. */
function TreeWithPanel({ tree }: { tree: Tree }) {
  const [address, setAddress] = useSearchParams();
  const centre = address.get(centreName) ?? "";
  const chosen = address.get(chosenName) ?? "";
  const { data: start } = useFirstPerson(tree.id);
  const middle = centre === "" ? start?.firstPerson?.personId : centre;
  const treeRef = useRef<HTMLDivElement>(null);
  const panelRef = useRef<HTMLElement>(null);

  const focusPanel = () => panelRef.current?.focus({ preventScroll: true });
  // The focus follows the address, so this also works for the button "back" of the browser.
  const lastChosen = useRef("");
  useEffect(() => {
    if (chosen !== "") {
      panelRef.current?.focus({ preventScroll: true });
    } else if (lastChosen.current !== "") {
      // The person may be outside the view, and then they have no card.
      (document.getElementById(cardId(lastChosen.current)) ?? treeRef.current)?.focus({ preventScroll: true });
    }
    lastChosen.current = chosen;
  }, [chosen]);

  // Half-typed changes are in a form inside the panel. This only says if there are any.
  const hasTyped = useRef(false);
  const setHasTyped = useCallback((next: boolean) => {
    hasTyped.current = next;
  }, []);
  const [next, setNext] = useState<{ personId: string }>();

  /** Chooses another person. An empty ID closes the panel. */
  const go = (personId: string) => {
    setAddress((old) => {
      const changed = new URLSearchParams(old);
      if (personId === "") changed.delete(chosenName);
      else changed.set(chosenName, personId);
      return changed;
    });
  };
  const choose = (personId: string) => {
    if (personId === chosen) focusPanel();
    else if (hasTyped.current) setNext({ personId });
    else go(personId);
  };
  const close = () => {
    choose("");
  };

  const pressKey = useEffectEvent((event: KeyboardEvent) => {
    // An open list or a question closes by itself first, and then this does not get the key.
    if (event.key === "Escape" && !event.defaultPrevented && !event.isComposing && chosen !== "") close();
  });
  useEffect(() => {
    const listen = (event: KeyboardEvent) => {
      pressKey(event);
    };
    document.addEventListener("keydown", listen);
    return () => {
      document.removeEventListener("keydown", listen);
    };
  }, []);

  const shared = { treeId: tree.id, chosenId: chosen === "" ? undefined : chosen, onChoose: choose };
  return (
    <div className="tree-view">
      <div className="tree-place" ref={treeRef} tabIndex={-1}>
        {centre === "" ? <AroundFirst {...shared} /> : <Around {...shared} personId={centre} />}
      </div>
      {chosen !== "" && (
        <PersonPanel
          ref={panelRef}
          tree={tree}
          personId={chosen}
          isInMiddle={chosen === middle}
          onChoose={choose}
          onShowAround={() => {
            setAddress({ [centreName]: chosen, [chosenName]: chosen });
          }}
          onFocus={focusPanel}
          onTyped={setHasTyped}
          onClose={close}
        />
      )}
      {next !== undefined && (
        <DiscardDialog
          onDiscard={() => {
            setNext(undefined);
            go(next.personId);
          }}
          onClose={() => {
            setNext(undefined);
          }}
        />
      )}
    </div>
  );
}

interface AroundProps {
  treeId: string;
  chosenId: string | undefined;
  onChoose: (personId: string) => void;
}

/** Asks the server who is first, because the address does not say who is in the middle. */
function AroundFirst(props: AroundProps) {
  const { treeId } = props;
  const { data: start, isError, refetch } = useFirstPerson(treeId);

  if (start === undefined) {
    return isError ? <ReadingProblem onTryAgain={() => void refetch()} /> : <Waiting />;
  }
  if (start.firstPerson === undefined) {
    return (
      <>
        <p>
          <FormattedMessage id="people.none" />
        </p>
        <AddFirstPerson treeId={treeId} />
      </>
    );
  }
  return <Around {...props} personId={start.firstPerson.personId} />;
}

/** Shows the tree around a person. */
function Around({ treeId, personId, ...rest }: AroundProps & { personId: string }) {
  const { data: view, error, refetch } = useTreeView(treeId, personId);

  // This comes before the data, because another window can delete a person whom this page still remembers.
  if (error?.problem === "notFound" || error?.problem === "badRequest") {
    return (
      <>
        <p>
          <FormattedMessage id="view.notInTree" />
        </p>
        <Link to={`/trees/${treeId}`}>
          <FormattedMessage id="view.aroundFirst" />
        </Link>
      </>
    );
  }
  if (view === undefined) {
    return error === null ? <Waiting /> : <ReadingProblem onTryAgain={() => void refetch()} />;
  }
  return <TreePicture view={view} {...rest} />;
}

function Waiting() {
  return (
    <p>
      <FormattedMessage id="reading.waiting" />
    </p>
  );
}
