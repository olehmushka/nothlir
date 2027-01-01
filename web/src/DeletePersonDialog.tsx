import { type ReactNode, useEffect, useRef, useState } from "react";
import { Button, Dialog, Heading, Modal, ModalOverlay } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { type Links, type LostLink, lostLinksOf, useDeletePerson, useLostLinks, usePathsAfterDeletion } from "./deletion";
import { unionKindMessageIds } from "./links";
import { MainName } from "./MainName";
import { NameForms } from "./NameForms";
import { NewerValue } from "./NewerValue";
import { formsOf, kindMessageIds, mainForms, type Person, sexMessageIds, useRemoveNamesAndSex } from "./people";
import { ReadingProblem } from "./ReadingProblem";
import { personButtonTexts, TreeProblemText } from "./TreeProblemText";
import type { Tree } from "./trees";

interface Props {
  tree: Tree;
  person: Person;
  /** Shows the tree without the person. It gets the IDs of the people who had a link to them. */
  onDeleted: (relativeIds: string[]) => Promise<void>;
  onClose: () => void;
}

// It keeps the name and the mark apart for a screen reader.
const space = " ";

const roleMessageIds = { parent: "link.parent", child: "link.child", partner: "link.partner" } as const;

/**
 * Asks before a person is deleted, and shows the links that are lost (GEN-017). When others lose their path to each
 * other, it offers to remove only the names and the sex (GEN-025).
 */
export function DeletePersonDialog({ tree, person, onDeleted, onClose }: Props) {
  const path = { treeId: tree.id, personId: person.id };
  const links = useLostLinks(path);
  const paths = usePathsAfterDeletion(path);
  const relativeIds = (seen: Links) => lostLinksOf(seen, person.id).map(({ personId }) => personId);
  const remove = useDeletePerson(path, (seen) => onDeleted(relativeIds(seen)));
  const keep = useRemoveNamesAndSex(path);
  // The user agrees to remove what they saw, so a newer value from the server does not change it (MAP-009).
  const [seen, setSeen] = useState(person);

  const isBusy = remove.isPending || keep.isPending;
  const newerPerson = keep.error?.newer;
  const readingProblem = links.error?.problem ?? paths.error?.problem;
  const problem = remove.error?.problem ?? keep.error?.problem;
  const afterDeletion = paths.data?.afterDeletion;
  const canKeep = afterDeletion !== "kept" && (seen.names.length > 0 || seen.sex !== undefined);

  // The list can be long, so the news at its top may be outside the screen of a phone.
  const news = useRef<HTMLDivElement>(null);
  const newer = remove.error?.newer ?? newerPerson;
  useEffect(() => {
    if (newer !== undefined) news.current?.focus();
  }, [newer]);

  function pressDelete(seenLinks: Links) {
    if (isBusy) return;
    keep.reset();
    remove.mutate(seenLinks);
  }

  function pressKeep() {
    if (isBusy) return;
    remove.reset();
    keep.mutate(seen, {
      onSuccess: onClose,
      onError: ({ newer }) => {
        if (newer !== undefined) setSeen(newer);
      },
    });
  }

  let readingText: ReactNode = null;
  if (readingProblem === "notFound") {
    readingText = <TreeProblemText problem={readingProblem} texts={personButtonTexts} />;
  } else if (readingProblem !== undefined) {
    readingText = (
      <ReadingProblem
        onTryAgain={() => {
          if (links.isError) void links.refetch();
          if (paths.isError) void paths.refetch();
        }}
      />
    );
  }

  return (
    <ModalOverlay
      isOpen
      onOpenChange={(isOpen) => {
        if (!isOpen) {
          onClose();
        }
      }}
    >
      <Modal>
        <Dialog role="alertdialog">
          <Heading slot="title" level={2}>
            <FormattedMessage
              id="deletion.question"
              values={{ name: <MainName key="name" forms={mainForms(seen, tree)} /> }}
            />
          </Heading>
          <div ref={news} tabIndex={-1} className="deletion-news">
            {remove.error?.newer !== undefined && (
              <NewerValue text={<FormattedMessage id="deletion.linksChanged" />} />
            )}
            {newerPerson !== undefined && (
              <NewerValue text={<FormattedMessage id="deletion.personChanged" />}>
                {newerPerson.names.map(({ id, forms }) => (
                  <NameForms key={id} forms={forms} />
                ))}
                <dl>
                  <dt>
                    <FormattedMessage id="sex.heading" />
                  </dt>
                  <dd>
                    <FormattedMessage
                      id={newerPerson.sex === undefined ? "sex.unknown" : sexMessageIds[newerPerson.sex.value]}
                    />
                  </dd>
                </dl>
              </NewerValue>
            )}
          </div>
          {links.data !== undefined && <LinkList links={lostLinksOf(links.data, person.id)} />}
          {/* A screen reader reads each change in this element aloud, so the element itself always stays on the page. */}
          <div aria-live="polite">
            {readingProblem === undefined && (links.data === undefined || afterDeletion === undefined) && (
              <p>
                <FormattedMessage id={links.data === undefined ? "reading.waiting" : "deletion.askingPaths"} />
              </p>
            )}
            {afterDeletion === "lost" && (
              <p>
                <FormattedMessage id="deletion.pathsLost" />
              </p>
            )}
            {afterDeletion === "not_known" && (
              <p>
                <FormattedMessage id="deletion.pathsNotKnown" />
              </p>
            )}
          </div>
          {readingText}
          {problem !== undefined && problem !== "changed" && (
            <TreeProblemText problem={problem} texts={personButtonTexts} />
          )}
          {/* Nobody can be deleted before the page knows what is lost. */}
          {links.data !== undefined && afterDeletion !== undefined && canKeep && (
            <>
              <p>
                <FormattedMessage id="deletion.keepExplained" />
              </p>
              <div className="button-row deletion-offer">
                <Button className="react-aria-Button main-button" onPress={pressKeep}>
                  <FormattedMessage id="deletion.keep" />
                </Button>
              </div>
            </>
          )}
          <div className="button-row">
            {links.data !== undefined && afterDeletion !== undefined && (
              <Button
                className={canKeep ? "react-aria-Button" : "react-aria-Button main-button"}
                onPress={() => {
                  pressDelete(links.data);
                }}
              >
                <FormattedMessage id="person.delete" />
              </Button>
            )}
            <Button onPress={onClose} autoFocus>
              <FormattedMessage id="person.cancel" />
            </Button>
          </div>
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}

function LinkList({ links }: { links: LostLink[] }) {
  if (links.length === 0) {
    return (
      <p>
        <FormattedMessage id="deletion.noLinks" />
      </p>
    );
  }
  return (
    <>
      <p>
        <FormattedMessage id="deletion.links" />
      </p>
      <ul className="lost-links">
        {links.map((link) => {
          const kindId = kindMessageIdOf(link);
          const person = <MainName key="person" forms={link.person === undefined ? [] : formsOf(link.person)} />;
          return (
            <li key={link.id}>
              <FormattedMessage id={roleMessageIds[link.role]} values={{ person }} />
              {kindId !== undefined && (
                <>
                  {space}
                  <span className="relative-mark">
                    <FormattedMessage id={kindId} />
                  </span>
                </>
              )}
            </li>
          );
        })}
      </ul>
      <p>
        <FormattedMessage id="deletion.peopleStay" />
      </p>
    </>
  );
}

/** Birth is the normal kind, so it has no text, as in the panel. */
function kindMessageIdOf(link: LostLink) {
  if (link.role === "partner") return link.kind && unionKindMessageIds[link.kind];
  return link.kind === "birth" ? undefined : kindMessageIds[link.kind];
}
