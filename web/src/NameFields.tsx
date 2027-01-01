import { useState } from "react";
import { Button, Input, Label, RadioGroup, TextField } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { Choice } from "./Choice";
import { useLanguage } from "./LanguageContext";
import { NameLanguageSelect } from "./NameLanguageSelect";
import { nameOfLanguage } from "./nameLanguages";
import { NameText } from "./NameText";
import { emptyForm, type FormValues, fullNameOf, hasText, type NameValues, originalOf, withoutForm } from "./nameValues";
import "./person.css";

interface Props {
  values: NameValues;
  onChange: (values: NameValues) => void;
  /** It says which surname the user should type, such as the one at birth (GEN-041). */
  surnameLabel: string;
  /** Shows a button that removes a form. A name has at least one form, so the last one has no button. */
  canRemoveForms?: boolean;
  /** The first field gets the focus. It is false in a form where something else comes before the name. */
  startsWithFocus?: boolean;
}

/** The fields of one name, with all its forms. */
export function NameFields({ values, onChange, surnameLabel, canRemoveForms = false, startsWithFocus = true }: Props) {
  const intl = useIntl();
  const { forms } = values;
  // The user can type in the first form at once, and then in each form that they add.
  const [formToFocus, setFormToFocus] = useState(startsWithFocus ? 0 : -1);

  return (
    <>
      {forms.map((form, index) => (
        // One name can have several forms in the same language (GEN-042), and a form has no ID.
        <FormFields
          key={index}
          values={form}
          onChange={(change) => {
            onChange({ ...values, forms: forms.map((one) => (one === form ? { ...one, ...change } : one)) });
          }}
          surnameLabel={surnameLabel}
          onRemove={
            canRemoveForms && forms.length > 1
              ? () => {
                  onChange(withoutForm(values, index));
                }
              : undefined
          }
          autoFocus={index === formToFocus}
        />
      ))}
      <NameLanguageSelect
        label={intl.formatMessage({ id: "name.addForm" })}
        placeholder={intl.formatMessage({ id: "name.chooseLanguage" })}
        value={null}
        onChange={(language) => {
          if (language !== null) {
            setFormToFocus(forms.length);
            onChange({ ...values, forms: [...forms, emptyForm(language)] });
          }
        }}
      />
      <OriginalChoice values={values} onChange={onChange} />
    </>
  );
}

interface FormFieldsProps {
  values: FormValues;
  onChange: (change: Partial<FormValues>) => void;
  surnameLabel: string;
  onRemove?: () => void;
  autoFocus: boolean;
}

function FormFields({ values, onChange, surnameLabel, onRemove, autoFocus }: FormFieldsProps) {
  const intl = useIntl();
  const { language: pageLanguage } = useLanguage();
  const { language, givenName, surname, fullName } = values;

  return (
    <fieldset className="name-form">
      <legend>{nameOfLanguage(pageLanguage.code, language)}</legend>
      <PartField
        label={intl.formatMessage({ id: "name.givenName" })}
        language={language}
        value={givenName}
        onChange={(next) => {
          onChange({ givenName: next });
        }}
        autoFocus={autoFocus}
      />
      <PartField
        label={surnameLabel}
        language={language}
        value={surname}
        onChange={(next) => {
          onChange({ surname: next });
        }}
      />
      <PartField
        label={intl.formatMessage({ id: "name.fullName" })}
        language={language}
        value={fullNameOf(values)}
        onChange={(next) => {
          onChange({ fullName: next });
        }}
        onBlur={() => {
          // The server makes an empty full name from the parts, so the field shows that too. It waits until the user
          // leaves, because an empty field is often the start of a correction.
          if (fullName?.trim() === "") {
            onChange({ fullName: null });
          }
        }}
      />
      {onRemove !== undefined && (
        <Button onPress={onRemove}>
          <FormattedMessage id="name.removeForm" />
        </Button>
      )}
    </fieldset>
  );
}

interface PartFieldProps {
  label: string;
  language: string;
  value: string;
  onChange: (value: string) => void;
  onBlur?: () => void;
  autoFocus?: boolean;
}

function PartField({ label, language, value, onChange, onBlur, autoFocus = false }: PartFieldProps) {
  return (
    <TextField value={value} onChange={onChange} onBlur={onBlur} autoFocus={autoFocus}>
      <Label>{label}</Label>
      {/* The name can be in another language than the page. An empty field follows the page (MAP-012). */}
      <Input lang={language} dir={value === "" ? undefined : "auto"} autoComplete="off" />
    </TextField>
  );
}

/** Lets the user choose the original (ONT-040). With fewer than two forms there is nothing to choose. */
function OriginalChoice({ values, onChange }: Pick<Props, "values" | "onChange">) {
  const { language: pageLanguage } = useLanguage();
  const { forms } = values;

  if (forms.filter(hasText).length < 2) {
    return null;
  }
  return (
    <RadioGroup
      value={String(originalOf(values))}
      onChange={(index) => {
        onChange({ ...values, chosenOriginal: Number(index) });
      }}
    >
      <Label>
        <FormattedMessage id="name.chooseOriginal" />
      </Label>
      {forms.map(
        (form, index) =>
          hasText(form) && (
            <Choice key={index} value={String(index)}>
              <FormattedMessage
                id="name.inLanguage"
                values={{
                  language: nameOfLanguage(pageLanguage.code, form.language),
                  name: (
                    <NameText key="name" language={form.language}>
                      {fullNameOf(form)}
                    </NameText>
                  ),
                }}
              />
            </Choice>
          ),
      )}
    </RadioGroup>
  );
}
