import { Button, Dialog, Heading, Modal, ModalOverlay } from "react-aria-components";
import { FormattedMessage } from "react-intl";

interface Props {
  onDiscard: () => void;
  onClose: () => void;
}

/** Asks before half-typed changes are lost. */
export function DiscardDialog({ onDiscard, onClose }: Props) {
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
            <FormattedMessage id="person.discardQuestion" />
          </Heading>
          <p>
            <FormattedMessage id="person.notSaved" />
          </p>
          <div className="button-row">
            <Button className="react-aria-Button main-button" onPress={onDiscard}>
              <FormattedMessage id="person.discard" />
            </Button>
            <Button onPress={onClose} autoFocus>
              <FormattedMessage id="person.keepEditing" />
            </Button>
          </div>
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}
