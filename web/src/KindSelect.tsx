import type { Ref } from "react";
import { Button, Label, ListBox, ListBoxItem, Popover, Select, SelectValue } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { kindMessageIds, type ParentageKind } from "./people";

// The most common ones come first.
const kinds = ["birth", "adoptive", "step", "foster", "guardian", "genetic", "other"] as const satisfies ParentageKind[];

interface Props {
  value: ParentageKind;
  onChange: (kind: ParentageKind) => void;
  /** The button that opens the list, for a page that puts the focus on it. */
  buttonRef?: Ref<HTMLButtonElement>;
}

/** Lets the user choose the kind of the link between a parent and a child (ONT-020). */
export function KindSelect({ value, onChange, buttonRef }: Props) {
  const intl = useIntl();
  return (
    <Select
      value={value}
      onChange={(next) => {
        const kind = kinds.find((one) => one === next);
        if (kind !== undefined) onChange(kind);
      }}
    >
      <Label>
        <FormattedMessage id="relative.kind" />
      </Label>
      <Button ref={buttonRef}>
        <SelectValue />
      </Button>
      <Popover>
        <ListBox>
          {kinds.map((kind) => {
            const text = intl.formatMessage({ id: kindMessageIds[kind] });
            return (
              <ListBoxItem key={kind} id={kind} textValue={text}>
                {text}
              </ListBoxItem>
            );
          })}
        </ListBox>
      </Popover>
    </Select>
  );
}
