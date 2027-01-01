import { Label, RadioGroup } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { Choice } from "./Choice";
import { type SexValue, sexMessageIds } from "./people";

interface Props {
  /** It is null when the sex is unknown (GEN-019). */
  value: SexValue | null;
  onChange: (value: SexValue | null) => void;
}

// React Aria needs a text for each choice, and this can't be a sex.
const unknown = "unknown";
const sexes = ["female", "male", "other"] as const;

export function SexField({ value, onChange }: Props) {
  return (
    <RadioGroup
      value={value ?? unknown}
      onChange={(next) => {
        onChange(sexes.find((sex) => sex === next) ?? null);
      }}
    >
      <Label>
        <FormattedMessage id="sex.heading" />
      </Label>
      <Choice value={unknown}>
        <FormattedMessage id="sex.unknown" />
      </Choice>
      {sexes.map((sex) => (
        <Choice key={sex} value={sex}>
          <FormattedMessage id={sexMessageIds[sex]} />
        </Choice>
      ))}
    </RadioGroup>
  );
}
