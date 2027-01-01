import type { UseMutationResult } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import { Button, Dialog, Heading, Modal, ModalOverlay } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { NewerValue } from "./NewerValue";
import { personButtonTexts, TreeProblemText } from "./TreeProblemText";
import type { TreeError } from "./trees";

interface Props<Link> {
  link: Link;
  kindOf: (link: Link) => ReactNode;
  remove: UseMutationResult<unknown, TreeError<Link>, { seen: Link }>;
  question: ReactNode;
  /** It says what a deletion does not delete. */
  whatStays: ReactNode;
  onDeleted: () => void;
  onClose: () => void;
}

/** Asks before a link or a couple is deleted. */
export function DeleteLinkDialog<Link>({ link, kindOf, remove, question, whatStays, onDeleted, onClose }: Props<Link>) {
  // The user agrees to delete what the question shows, so a newer link from the server does not change it (MAP-009).
  const [seen, setSeen] = useState(link);
  const problem = remove.error?.problem;
  const newer = remove.error?.newer;

  function press() {
    if (remove.isPending) {
      return;
    }
    remove.mutate(
      { seen },
      {
        onSuccess: onDeleted,
        onError: ({ newer }) => {
          if (newer !== undefined) {
            setSeen(() => newer);
          }
        },
      },
    );
  }

  return (
    <ModalOverlay
      isOpen
      onOpenChange={(isOpen) => {
        if (!isOpen) {
          onClose();
        }
      }}
    >
      <Modal>
        <Dialog role="alertdialog">
          <Heading slot="title" level={2}>
            {question}
          </Heading>
          <p>{whatStays}</p>
          {newer !== undefined && (
            <NewerValue text={<FormattedMessage id="link.changedBeforeDelete" />}>
              <p>{kindOf(newer)}</p>
            </NewerValue>
          )}
          {problem !== undefined && problem !== "changed" && (
            <TreeProblemText problem={problem} texts={personButtonTexts} />
          )}
          <div className="button-row">
            <Button className="react-aria-Button main-button" onPress={press}>
              <FormattedMessage id="person.delete" />
            </Button>
            <Button onPress={onClose} autoFocus>
              <FormattedMessage id="person.cancel" />
            </Button>
          </div>
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}
