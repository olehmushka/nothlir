import { useMemo } from "react";
import {
  Autocomplete,
  Button,
  Input,
  Label,
  ListBox,
  ListBoxItem,
  Popover,
  SearchField,
  Select,
  SelectValue,
  useFilter,
} from "react-aria-components";
import { useIntl } from "react-intl";

import { useLanguage } from "./LanguageContext";
import { nameLanguages, nameOfLanguage } from "./nameLanguages";

interface Props {
  label: string;
  value: string | null;
  onChange: (code: string | null) => void;
  /** The text of the choice without a language. If it is missing, the user must choose a language. */
  none?: string;
  /** The text of the button while no language is chosen. */
  placeholder?: string;
  isInvalid?: boolean;
}

// React Aria needs a key for each choice, and this can't be the code of a language.
const noneKey = "none";

/** Lets the user choose the language of names from all languages, and find one by typing a part of it. */
export function NameLanguageSelect({ label, value, onChange, none, placeholder, isInvalid = false }: Props) {
  const { language } = useLanguage();
  const intl = useIntl();
  const { contains } = useFilter({ sensitivity: "base" });

  const choices = useMemo(() => {
    const all = nameLanguages(language.code);
    if (value !== null && !all.some(({ code }) => code === value)) {
      all.unshift({ code: value, name: nameOfLanguage(language.code, value) });
    }
    return none === undefined ? all : [{ code: noneKey, name: none }, ...all];
  }, [language.code, value, none]);

  return (
    <Select
      className="react-aria-Select name-language"
      value={value ?? (none === undefined ? null : noneKey)}
      placeholder={placeholder}
      onChange={(key) => {
        onChange(key === noneKey ? null : String(key));
      }}
      isInvalid={isInvalid}
    >
      <Label>{label}</Label>
      <Button>
        <SelectValue />
      </Button>
      <Popover className="react-aria-Popover name-language-list">
        <Autocomplete filter={contains}>
          <SearchField aria-label={intl.formatMessage({ id: "tree.findLanguage" })} autoFocus>
            <Input placeholder={intl.formatMessage({ id: "tree.findLanguage" })} />
          </SearchField>
          <ListBox renderEmptyState={() => intl.formatMessage({ id: "tree.noLanguageFound" })}>
            {choices.map(({ code, name }) => (
              <ListBoxItem key={code} id={code} textValue={name}>
                {name}
              </ListBoxItem>
            ))}
          </ListBox>
        </Autocomplete>
      </Popover>
    </Select>
  );
}
