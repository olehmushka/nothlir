import { useEffect, useState } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { askHealth, type Health } from "./health";

const messageIds = {
  waiting: "server.waiting",
  works: "server.works",
  databaseUnavailable: "server.databaseUnavailable",
  noConnection: "server.noConnection",
} as const;

export function ServerState() {
  const [state, setState] = useState<Health | "waiting">("waiting");
  const [question, setQuestion] = useState(1);

  useEffect(() => {
    const current = new AbortController();
    void askHealth(current.signal).then((health) => {
      // An old answer must not replace the answer to a newer question.
      if (!current.signal.aborted) {
        setState(health);
      }
    });
    return () => {
      current.abort();
    };
  }, [question]);

  function askAgain() {
    setState("waiting");
    setQuestion(question + 1);
  }

  // The page of a tree shows only a problem. The first answer is not there yet when a page opens, so this is not a problem.
  const isQuiet = state === "works" || (state === "waiting" && question === 1);

  return (
    <div className="server-state" data-quiet={isQuiet || undefined}>
      {/* A screen reader reads each change in this element aloud, so the element itself always stays on the page. */}
      <p role="status">
        <FormattedMessage id={messageIds[state]} />
      </p>
      <Button onPress={askAgain}>
        <FormattedMessage id="server.askAgain" />
      </Button>
    </div>
  );
}
