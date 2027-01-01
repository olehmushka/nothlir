import { useState } from "react";
import { Button, Dialog, Heading, Modal, ModalOverlay } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { NameForms } from "./NameForms";
import { NameText } from "./NameText";
import { NewerValue } from "./NewerValue";
import { type Name, shownForm, useDeleteName } from "./people";
import { personButtonTexts, TreeProblemText } from "./TreeProblemText";
import type { Tree } from "./trees";

interface Props {
  tree: Tree;
  personId: string;
  name: Name;
  onDeleted: () => void;
  onClose: () => void;
}

/** Asks before a name is deleted. */
export function DeleteNameDialog({ tree, personId, name, onDeleted, onClose }: Props) {
  const remove = useDeleteName({ treeId: tree.id, personId });
  // The user agrees to delete what the question shows, so a newer name from the server does not change it (MAP-009).
  const [seen, setSeen] = useState(name);
  const form = shownForm(seen, tree);
  const problem = remove.error?.problem;
  const newer = remove.error?.newer;

  function press() {
    if (remove.isPending) {
      return;
    }
    remove.mutate(seen, {
      onSuccess: onDeleted,
      onError: ({ newer }) => {
        if (newer !== undefined) {
          setSeen(newer);
        }
      },
    });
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
            <FormattedMessage
              id="name.deleteQuestion"
              values={{
                name: (
                  <NameText key="name" language={form?.language}>
                    {form?.fullName ?? ""}
                  </NameText>
                ),
              }}
            />
          </Heading>
          <p>
            <FormattedMessage id="name.deleteAllForms" />
          </p>
          {newer !== undefined && (
            <NewerValue text={<FormattedMessage id="name.changedBeforeDelete" />}>
              <NameForms forms={newer.forms} />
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
