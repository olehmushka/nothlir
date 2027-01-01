import { Button } from "react-aria-components";
import { useIntl } from "react-intl";
import { useNavigate } from "react-router";

import type { components } from "./api.gen";
import { initialsOf } from "./initials";
import { MainName } from "./MainName";
import { sexMessageIds } from "./people";
import type { Place, Sizes } from "./tree/places";

// It keeps the name and the sex apart for a screen reader.
const space = " ";

interface Props {
  treeId: string;
  person: components["schemas"]["ViewedPerson"];
  place: Place;
  sizes: Sizes;
}

/** One person in the picture of the tree. Every card has the same size, and a name that is too long is cut. */
export function PersonCard({ treeId, person, place, sizes }: Props) {
  const intl = useIntl();
  const navigate = useNavigate();
  const { id, name, secondName, sex } = person;
  const initials = name && initialsOf(name.fullName);

  return (
    <Button
      className="person-card"
      // The places are mirrored already, so "left" is right in every language.
      style={{ left: place.x, width: sizes.cardWidth, height: sizes.cardHeight }}
      onPress={() => void navigate(`/trees/${treeId}/people/${id}`)}
    >
      <span className="person-names">
        <MainName forms={[name, secondName].filter((form) => form !== undefined)} />
      </span>
      {space}
      {/* The shape shows the sex too, and a screen reader says the word and not the initials. */}
      {sex === undefined ? (
        <span className="person-sign" aria-hidden>
          {initials}
        </span>
      ) : (
        <span className={`person-sign ${sex}`} role="img" aria-label={intl.formatMessage({ id: sexMessageIds[sex] })}>
          {initials}
        </span>
      )}
    </Button>
  );
}
