import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";

/** The buttons at the end of a form that opens inside a page. */
export function FormButtons({ onCancel }: { onCancel: () => void }) {
  return (
    <div className="button-row">
      <Button type="submit" className="react-aria-Button main-button">
        <FormattedMessage id="tree.save" />
      </Button>
      <Button onPress={onCancel}>
        <FormattedMessage id="person.cancel" />
      </Button>
    </div>
  );
}
