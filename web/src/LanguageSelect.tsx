import { Button, Label, ListBox, ListBoxItem, Popover, Select, SelectValue } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { useLanguage } from "./LanguageContext";
import { findLanguage, languages } from "./languages";
import "./LanguageSelect.css";

export function LanguageSelect() {
  const { language, changeLanguage } = useLanguage();

  return (
    <Select
      value={language.code}
      onChange={(code) => {
        const next = findLanguage(code);
        if (next !== undefined) {
          changeLanguage(next);
        }
      }}
    >
      <Label>
        <FormattedMessage id="language.label" />
      </Label>
      <Button>
        <SelectValue />
      </Button>
      <Popover className="language-list">
        <ListBox>
          {languages.map(({ code, name }) => (
            <ListBoxItem key={code} id={code} textValue={name}>
              {/* A screen reader needs the language of each name to say it correctly. */}
              <span lang={code}>{name}</span>
            </ListBoxItem>
          ))}
        </ListBox>
      </Popover>
    </Select>
  );
}
