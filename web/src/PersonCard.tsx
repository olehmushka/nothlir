import type { FocusEvent } from "react";
import { Button, type PressEvent } from "react-aria-components";
import { useIntl } from "react-intl";

import type { components } from "./api.gen";
import { initialsOf } from "./initials";
import { MainName } from "./MainName";
import { sexMessageIds } from "./people";
import type { Place, Sizes } from "./tree/places";

// It keeps the name and the sex apart for a screen reader.
const space = " ";

interface Props {
  person: components["schemas"]["ViewedPerson"];
  place: Place;
  sizes: Sizes;
  onFocus: (event: FocusEvent) => void;
  onPress: (event: PressEvent) => void;
}

/** One person in the picture of the tree. Every card has the same size, and a name that is too long is cut. */
export function PersonCard({ person, place, sizes, onFocus, onPress }: Props) {
  const intl = useIntl();
  const { name, secondName, sex } = person;
  const initials = name && initialsOf(name.fullName);

  return (
    <Button
      className="person-card"
      // The places are mirrored already, so "left" is right in every language.
      style={{ left: place.x, top: place.y, width: sizes.cardWidth, height: sizes.cardHeight }}
      onFocus={onFocus}
      onPress={onPress}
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
