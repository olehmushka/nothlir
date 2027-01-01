import { Button } from "react-aria-components";
import { FormattedMessage, type IntlShape, useIntl } from "react-intl";

import type { components } from "./api.gen";
import { MainName } from "./MainName";
import { type Relatives, useRelatives } from "./people";
import { PersonSection } from "./PersonSection";
import { ReadingProblem } from "./ReadingProblem";

type Parentage = components["schemas"]["Parentage"];
type Sibling = Relatives["siblings"][number];
type RelatedPerson = Relatives["people"][number];

const kindMessageIds = {
  genetic: "relatives.genetic",
  adoptive: "relatives.adoptive",
  foster: "relatives.foster",
  step: "relatives.step",
  guardian: "relatives.guardian",
  other: "relatives.other",
} as const;

// It keeps the name and the mark apart for a screen reader.
const space = " ";

interface Props {
  treeId: string;
  personId: string;
  onChoose: (personId: string) => void;
}

/** Shows the relatives of a person in groups. A press on one of them chooses them (KIN-027). */
export function RelativeGroups({ treeId, personId, onChoose }: Props) {
  const intl = useIntl();
  const { data: relatives, isError, refetch } = useRelatives(treeId, personId);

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
  const groups = [
    {
      heading: "view.parents",
      members: relatives.parents.map(({ personId, parentages }) => ({ personId, mark: kindsOf(intl, parentages) })),
    },
    { heading: "relatives.partners", members: relatives.partners.map(({ personId }) => ({ personId, mark: "" })) },
    {
      heading: "view.children",
      members: relatives.children.map(({ personId, parentages }) => ({ personId, mark: kindsOf(intl, parentages) })),
    },
    {
      heading: "relatives.siblings",
      members: relatives.siblings.map((sibling) => ({
        personId: sibling.personId,
        mark: siblingMark(intl, sibling, people.get(sibling.personId)),
      })),
    },
  ];

  return groups
    .filter(({ members }) => members.length > 0)
    .map(({ heading, members }) => (
      <PersonSection key={heading} heading={<FormattedMessage id={heading} />}>
        <ul className="relatives">
          {members.map(({ personId, mark }) => {
            const person = people.get(personId);
            return (
              <li key={personId}>
                <Button
                  onPress={() => {
                    onChoose(personId);
                  }}
                >
                  <MainName forms={[person?.name, person?.secondName].filter((form) => form !== undefined)} />
                  {space}
                  {mark !== "" && <span className="relative-mark">{mark}</span>}
                </Button>
              </li>
            );
          })}
        </ul>
      </PersonSection>
    ));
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
