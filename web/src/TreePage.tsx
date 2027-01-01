import { type RefObject, useCallback, useEffect, useEffectEvent, useRef, useState } from "react";
import { FormattedMessage } from "react-intl";
import { Link, useLocation, useParams, useSearchParams } from "react-router";

import { AddFirstPerson } from "./AddFirstPerson";
import { DiscardDialog } from "./DiscardDialog";
import { NotFoundPage } from "./NotFoundPage";
import { cardId } from "./PersonCard";
import { type NameForm, useForgetPerson } from "./people";
import { PersonPanel } from "./PersonPanel";
import { ReadingProblem } from "./ReadingProblem";
import type { RelativeLink } from "./RelativeForm";
import { type Restored, restoredIn } from "./restoration";
import { centreName, chosenName } from "./treeAddress";
import { DeletedNotice, LostLinksNotice } from "./TreeNotice";
import { type Added, type PlaceOf, TreePicture } from "./TreePicture";
import { type Tree, useTree } from "./trees";
import { useFirstPerson, useReadFirstPerson, useReadTreeView, useTreeView } from "./treeView";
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

type Notice = { kind: "deleted"; personId: string; forms: NameForm[] } | { kind: "restored"; restored: Restored };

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
  /** The person who was just deleted, and the people who can get the focus now. */
  const deleted = useRef<{ personId: string; focusIds: string[] }>(undefined);
  const [focusNextId, setFocusNextId] = useState<string>();
  const forgetPerson = useForgetPerson(tree.id);
  const leaveDeleted = useEffectEvent(() => {
    const gone = deleted.current;
    deleted.current = undefined;
    if (gone === undefined) return false;
    const cards = gone.focusIds.map((id) => document.getElementById(cardId(id)));
    (cards.find((card) => card !== null) ?? treeRef.current)?.focus({ preventScroll: true });
    // Only now the page does not ask for this person any more, so it never shows that they are missing.
    forgetPerson(gone.personId);
    return true;
  });
  // The focus follows the address, so this also works for the button "back" of the browser.
  const lastChosen = useRef("");
  useEffect(() => {
    if (chosen !== "") {
      panelRef.current?.focus({ preventScroll: true });
    } else if (!leaveDeleted() && lastChosen.current !== "") {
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
  /** What the user asked for while something was not saved. */
  const [next, setNext] = useState<{ act: () => void }>();
  const askFirst = (act: () => void) => {
    if (hasTyped.current) setNext({ act });
    else act();
  };

  const [form, setForm] = useState<{ fromId: string; link: RelativeLink }>();
  // The form belongs to one person. The button "back" of the browser can choose another one.
  if (form !== undefined && form.fromId !== chosen) setForm(undefined);
  const openForm = (link: RelativeLink) => {
    if (form?.link === link) {
      focusPanel();
      return;
    }
    askFirst(() => {
      setForm({ fromId: chosen, link });
    });
  };

  const readView = useReadTreeView(tree.id);
  const isInView = async (personId: string, centreId: string) =>
    (await readView(centreId)).people.some(({ id }) => id === personId);
  const placeOf = useRef<PlaceOf>(null);
  /** The person who was added last, while nobody else was chosen after them. */
  const [added, setAdded] = useState<Added>();
  /**
   * KIN-028: the new person must be in the tree. The tree goes only three links from the middle, so they can be too far
   * away. Then the person from whom they were added comes into the middle, but stays in the same place of the window.
   */
  const prepareAdded = async (personId: string) => {
    const fromId = chosen;
    let needsCentre = false;
    try {
      needsCentre = middle === undefined || !(await isInView(personId, middle));
      // After this, the page has the new tree at once, and nothing blinks.
      if (needsCentre) await readView(fromId);
    } catch {
      // The person is saved. When the page can't read the tree, it says so in the place of the tree.
    }
    return () => {
      setAdded({ personId, fromId, place: placeOf.current?.(fromId) });
      setAddress((old) => {
        const changed = new URLSearchParams(old);
        if (needsCentre) changed.set(centreName, fromId);
        changed.set(chosenName, personId);
        return changed;
      });
    };
  };

  const readFirstPerson = useReadFirstPerson(tree.id);
  /** A message over the tree. The list of deleted people can send one too, when it opens the tree. */
  const location = useLocation();
  const [notice, setNotice] = useState<Notice | undefined>(() => {
    const restored = restoredIn(location.state);
    return restored && { kind: "restored", restored };
  });
  /** GEN-026: shows the person who is back. The tree moves only when they are too far from the middle. */
  const showRestored = async (restored: Restored) => {
    const { id } = restored.person;
    let needsCentre = true;
    try {
      needsCentre = middle === undefined || !(await isInView(id, middle));
      // After this, the page has the new tree at once, and nothing blinks.
      if (needsCentre) await readView(id);
    } catch {
      // The person is restored. When the page can't read the tree, it says so in the place of the tree.
    }
    setNotice(restored.lostLinks.length === 0 ? undefined : { kind: "restored", restored });
    askFirst(() => {
      setAdded(undefined);
      setFocusNextId(undefined);
      setAddress((old) => {
        const changed = new URLSearchParams(old);
        if (needsCentre) changed.set(centreName, id);
        changed.set(chosenName, id);
        return changed;
      });
    });
  };
  const closeLostLinks = () => {
    setNotice(undefined);
    // Without this, the message would be there again when the page is loaded again.
    if (restoredIn(location.state) !== undefined) setAddress((old) => old, { replace: true });
    (panelRef.current ?? treeRef.current)?.focus({ preventScroll: true });
  };

  /**
   * GEN-017: shows the tree without the chosen person, who is deleted now. When they were in the middle, one of their
   * relatives comes there, or the first person of the tree when they had none.
   */
  const showWithoutChosen = async (forms: NameForm[], relativeIds: string[]) => {
    const wasMiddle = middle === undefined || middle === chosen;
    let focusIds: string[] = [];
    try {
      const nextMiddle = wasMiddle ? (relativeIds[0] ?? (await readFirstPerson()).firstPerson?.personId) : middle;
      if (nextMiddle !== undefined) {
        // After this, the page has the new tree at once, and nothing blinks.
        const shown = new Set((await readView(nextMiddle)).people.map(({ id }) => id));
        focusIds = [...relativeIds.filter((id) => shown.has(id)), nextMiddle];
      }
    } catch {
      // The person is deleted. When the page can't read the tree, it says so in the place of the tree.
    }
    deleted.current = { personId: chosen, focusIds };
    setNotice({ kind: "deleted", personId: chosen, forms });
    setFocusNextId(focusIds.at(-1));
    setAdded(undefined);
    setAddress(
      (old) => {
        const changed = new URLSearchParams(old);
        changed.delete(chosenName);
        if (wasMiddle) {
          if (relativeIds[0] === undefined) changed.delete(centreName);
          else changed.set(centreName, relativeIds[0]);
        }
        return changed;
      },
      // The button "back" of the browser must not open a person who is gone.
      { replace: true },
    );
  };

  /** Chooses another person. An empty ID closes the panel. */
  const go = (personId: string) => {
    setAdded(undefined);
    setFocusNextId(undefined);
    setAddress((old) => {
      const changed = new URLSearchParams(old);
      if (personId === "") changed.delete(chosenName);
      else changed.set(chosenName, personId);
      return changed;
    });
  };
  const choose = (personId: string) => {
    if (personId === chosen) focusPanel();
    else {
      askFirst(() => {
        go(personId);
      });
    }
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

  const shared = {
    treeId: tree.id,
    chosenId: chosen === "" ? undefined : chosen,
    added: added?.personId === chosen ? added : undefined,
    focusNextId,
    placeOf,
    onChoose: choose,
    onAdd: openForm,
  };
  return (
    <div className="tree-view">
      <div className="tree-side">
        <div className="tree-place" ref={treeRef} tabIndex={-1}>
          {centre === "" ? <AroundFirst {...shared} /> : <Around {...shared} personId={centre} />}
        </div>
        {/* A screen reader reads each change in this element aloud, so the element itself always stays on the page. */}
        <div aria-live="polite">
          {notice?.kind === "deleted" && (
            // A new key for each person, so that each message has its whole time.
            <DeletedNotice
              key={notice.personId}
              treeId={tree.id}
              personId={notice.personId}
              forms={notice.forms}
              onRestored={(restored) => void showRestored(restored)}
              onTimeUp={() => {
                setNotice(undefined);
              }}
            />
          )}
        </div>
        {notice?.kind === "restored" && (
          <LostLinksNotice tree={tree} restored={notice.restored} onClose={closeLostLinks} />
        )}
      </div>
      {chosen !== "" && (
        <PersonPanel
          ref={panelRef}
          tree={tree}
          personId={chosen}
          isInMiddle={chosen === middle}
          onChoose={choose}
          onShowAround={() => {
            setAdded(undefined);
            setAddress({ [centreName]: chosen, [chosenName]: chosen });
          }}
          onFocus={focusPanel}
          onTyped={setHasTyped}
          form={form?.link}
          onOpenForm={openForm}
          onCloseForm={() => {
            setForm(undefined);
            focusPanel();
          }}
          onAdded={prepareAdded}
          onDeleted={showWithoutChosen}
          onClose={close}
        />
      )}
      {next !== undefined && (
        <DiscardDialog
          onDiscard={() => {
            setNext(undefined);
            next.act();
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
  added: Added | undefined;
  focusNextId: string | undefined;
  placeOf: RefObject<PlaceOf | null>;
  onChoose: (personId: string) => void;
  onAdd: (link: RelativeLink) => void;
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
