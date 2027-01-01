import { Label, RadioGroup } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { Choice } from "./Choice";
import { type UnionKindValue, unionKindMessageIds } from "./links";

interface Props {
  /** It is null when the kind is not known. */
  value: UnionKindValue | null;
  onChange: (value: UnionKindValue | null) => void;
}

// React Aria needs a text for each choice, and this can't be a kind.
const notKnown = "notKnown";
const kinds = ["marriage", "civil_partnership", "living_together"] as const;

/** Lets the user choose the kind of a couple (GEN-012). */
export function UnionKindField({ value, onChange }: Props) {
  return (
    <RadioGroup
      value={value ?? notKnown}
      onChange={(next) => {
        onChange(kinds.find((kind) => kind === next) ?? null);
      }}
    >
      <Label>
        <FormattedMessage id="union.kind" />
      </Label>
      <Choice value={notKnown}>
        <FormattedMessage id="relative.notKnown" />
      </Choice>
      {kinds.map((kind) => (
        <Choice key={kind} value={kind}>
          <FormattedMessage id={unionKindMessageIds[kind]} />
        </Choice>
      ))}
    </RadioGroup>
  );
}
