import { Input, Label, TextField } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { NameLanguageSelect } from "./NameLanguageSelect";
import type { TreeProblem, TreeValues } from "./trees";

interface Props {
  values: TreeValues;
  onChange: (change: Partial<TreeValues>) => void;
  problem: TreeProblem | undefined;
}

/** The fields of a new tree, and of a tree that the user changes. */
export function TreeFields({ values, onChange, problem }: Props) {
  const intl = useIntl();

  return (
    <>
      <TextField
        value={values.name}
        onChange={(name) => {
          onChange({ name });
        }}
        isInvalid={problem === "nameEmpty"}
      >
        <Label>
          <FormattedMessage id="tree.name" />
        </Label>
        {/* The name can be in another language than the page. An empty field follows the page (MAP-012). */}
        <Input dir={values.name === "" ? undefined : "auto"} autoComplete="off" />
      </TextField>
      <NameLanguageSelect
        label={intl.formatMessage({ id: "tree.mainLanguage" })}
        value={values.mainLanguage}
        onChange={(mainLanguage) => {
          if (mainLanguage !== null) {
            onChange({ mainLanguage });
          }
        }}
        isInvalid={problem === "languagesEqual"}
      />
      <NameLanguageSelect
        label={intl.formatMessage({ id: "tree.secondLanguage" })}
        value={values.secondLanguage}
        onChange={(secondLanguage) => {
          onChange({ secondLanguage });
        }}
        none={intl.formatMessage({ id: "tree.noSecondLanguage" })}
        isInvalid={problem === "languagesEqual"}
      />
    </>
  );
}
