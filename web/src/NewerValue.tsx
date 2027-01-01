import type { ReactNode } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import "./trees.css";

interface Props {
  /** It says what another window changed, and what the user can do. */
  text: ReactNode;
  /** The newer value. */
  children?: ReactNode;
  /** Without it, there is no button that keeps the newer value. */
  onTake?: () => void;
}

/** Shows the value that another window saved first (MAP-009). A screen reader reads it aloud. */
export function NewerValue({ text, children, onTake }: Props) {
  return (
    <div role="alert" className="newer-values">
      <p className="problem">{text}</p>
      {children}
      {onTake !== undefined && (
        <Button onPress={onTake}>
          <FormattedMessage id="tree.useNewer" />
        </Button>
      )}
    </div>
  );
}
