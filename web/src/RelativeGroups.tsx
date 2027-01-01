import { type RefObject, useEffect, useState } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage, type IntlShape, useIntl } from "react-intl";

import { ParentageEditor, UnionEditor } from "./LinkEditor";
import { type Parentage, type Union, unionKindMessageIds } from "./links";
import { MainName } from "./MainName";
import { formsOf, kindMessageIds, type Relatives, useRelatives } from "./people";
import { PersonSection } from "./PersonSection";
import { ReadingProblem } from "./ReadingProblem";

type Sibling = Relatives["siblings"][number];
type RelatedPerson = Relatives["people"][number];

/** A link that the user can change, and what the relative is to the chosen person. */
type Link = { role: "parent" | "child"; parentage: Parentage } | { role: "partner"; union: Union };

/** The relative is kept too, because another window can delete the link while the form is open. */
type Editing = Link & { relative: RelatedPerson | undefined };

interface Member {
  personId: string;
  mark: string;
  links: Link[];
}

// It keeps the name and the mark apart for a screen reader.
const space = " ";

const headings = { parent: "link.parent", child: "link.child", partner: "link.partner" } as const;

const idOf = (link: Link) => (link.role === "partner" ? link.union.id : link.parentage.id);
const buttonId = (link: Link) => `change-${idOf(link)}`;

interface Props {
  treeId: string;
  personId: string;
  onChoose: (personId: string) => void;
  /** Tells if an open form holds something that is not saved. */
  onTyped: (hasTyped: boolean) => void;
  /** It gets the focus when the link is gone, and its button with it. */
  afterDeletion: RefObject<HTMLButtonElement | null>;
}

/**
 * Shows the relatives of a person in groups. A press on one of them chooses them (KIN-027). The user can also change one
 * link at a time, and the form for it takes the place of the groups.
 */
export function RelativeGroups({ treeId, personId, onChoose, onTyped, afterDeletion }: Props) {
  const intl = useIntl();
  const { data: relatives, isError, refetch } = useRelatives(treeId, personId);
  const [editing, setEditing] = useState<Editing | null>(null);
  // The button that opened the form is not there while the form is open. Afterwards it gets the focus back.
  const [closed, setClosed] = useState<{ buttonId: string | null } | null>(null);
  useEffect(() => {
    if (closed === null) return;
    const button = closed.buttonId === null ? null : document.getElementById(closed.buttonId);
    (button ?? afterDeletion.current)?.focus();
  }, [closed, afterDeletion]);

  if (relatives === undefined) {
    return isError ? (
      <ReadingProblem onTryAgain={() => void refetch()} />
    ) : (
      <p>
        <FormattedMessage id="reading.waiting" />
      </p>
    );
  }
  const people = new Map(relatives.people.map((person) => [person.id, person]));

  if (editing !== null) {
    const person = <NameOf key="person" person={people.get(personId)} />;
    const relative = <NameOf key="relative" person={editing.relative} />;
    const shared = {
      treeId,
      heading: <FormattedMessage id={headings[editing.role]} values={{ person: relative }} />,
      onTyped,
      onClose: () => {
        setEditing(null);
        setClosed({ buttonId: buttonId(editing) });
      },
      onDeleted: () => {
        setEditing(null);
        setClosed({ buttonId: null });
      },
    };
    if (editing.role === "partner") {
      return <UnionEditor {...shared} union={editing.union} person={person} partner={relative} />;
    }
    const isParent = editing.role === "parent";
    return (
      <ParentageEditor
        {...shared}
        parentage={editing.parentage}
        child={isParent ? person : relative}
        parent={isParent ? relative : person}
      />
    );
  }

  const linkedBy = (role: "parent" | "child") => (relative: { personId: string; parentages: Parentage[] }): Member => ({
    personId: relative.personId,
    mark: kindsOf(intl, relative.parentages),
    links: relative.parentages.map((parentage) => ({ role, parentage })),
  });
  const groups = [
    { heading: "view.parents", members: relatives.parents.map(linkedBy("parent")) },
    {
      heading: "relatives.partners",
      members: relatives.partners.map(({ personId, union }): Member => ({
        personId,
        mark: intl.formatMessage({
          id: union.kind === undefined ? "union.notKnown" : unionKindMessageIds[union.kind.value],
        }),
        links: [{ role: "partner", union }],
      })),
    },
    { heading: "view.children", members: relatives.children.map(linkedBy("child")) },
    {
      heading: "relatives.siblings",
      members: relatives.siblings.map((sibling): Member => ({
        personId: sibling.personId,
        mark: siblingMark(intl, sibling, people.get(sibling.personId)),
        // Brothers and sisters are found from the links to the parents, so there is no link to change (ONT-020).
        links: [],
      })),
    },
  ];

  return groups
    .filter(({ members }) => members.length > 0)
    .map(({ heading, members }) => (
      <PersonSection key={heading} heading={<FormattedMessage id={heading} />}>
        <ul className="relatives">
          {members.map(({ personId, mark, links }) => {
            const nameId = `${heading}-${personId}`;
            return (
              <li key={personId}>
                <Button
                  id={nameId}
                  className="react-aria-Button relative-name"
                  onPress={() => {
                    onChoose(personId);
                  }}
                >
                  <NameOf person={people.get(personId)} />
                  {space}
                  {mark !== "" && <span className="relative-mark">{mark}</span>}
                </Button>
                {links.map((link) => (
                  // Many buttons have the same text, so a screen reader also reads whom this one is about.
                  <Button
                    key={idOf(link)}
                    id={buttonId(link)}
                    aria-describedby={nameId}
                    onPress={() => {
                      setEditing({ ...link, relative: people.get(personId) });
                    }}
                  >
                    {link.role === "partner" ? (
                      <FormattedMessage id="union.change" />
                    ) : links.length === 1 ? (
                      <FormattedMessage id="link.change" />
                    ) : (
                      <FormattedMessage
                        id="link.changeOne"
                        values={{ kind: intl.formatMessage({ id: kindMessageIds[link.parentage.kind] }) }}
                      />
                    )}
                  </Button>
                ))}
              </li>
            );
          })}
        </ul>
      </PersonSection>
    ));
}

function NameOf({ person }: { person: RelatedPerson | undefined }) {
  return <MainName forms={person === undefined ? [] : formsOf(person)} />;
}

/** Names the kinds of the links to one person. Birth is the normal one, so it has no text. */
function kindsOf(intl: IntlShape, parentages: Parentage[]): string {
  const kinds = parentages.map(({ kind }) => kind).filter((kind) => kind !== "birth");
  return intl.formatList(
    kinds.map((kind) => intl.formatMessage({ id: kindMessageIds[kind] })),
    { type: "unit" },
  );
}

/** KIN-004: two shared birth parents make full siblings, and these have no text. */
function siblingMark(intl: IntlShape, { sharedParents, birthParentMissing }: Sibling, person?: RelatedPerson): string {
  const shared = sharedParents.filter(({ birth }) => birth).length;
  if (shared >= 2) {
    return "";
  }
  if (shared === 0) {
    return intl.formatMessage({ id: "relatives.noSharedBirthParent" });
  }
  return birthParentMissing
    ? intl.formatMessage({ id: "relatives.fullOrHalf" })
    : intl.formatMessage({ id: "relatives.half" }, { sex: person?.sex ?? "other" });
}
