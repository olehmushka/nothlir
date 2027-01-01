import type { ReactNode } from "react";
import { RadioButton, RadioField } from "react-aria-components";

/** One radio button with its text. It goes inside a RadioGroup. */
export function Choice({ value, children }: { value: string; children: ReactNode }) {
  return (
    <RadioField value={value}>
      <RadioButton>
        {/* A text with several parts stays in one piece next to the circle. */}
        <span>{children}</span>
      </RadioButton>
    </RadioField>
  );
}
