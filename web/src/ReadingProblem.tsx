import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";

/** Takes the place of data that the page could not read from the server. */
export function ReadingProblem({ onTryAgain }: { onTryAgain: () => void }) {
  return (
    <div role="alert">
      <p className="problem">
        <FormattedMessage id="reading.problem" />
      </p>
      <Button onPress={onTryAgain}>
        <FormattedMessage id="reading.tryAgain" />
      </Button>
    </div>
  );
}
