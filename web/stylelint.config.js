// The page also goes from right to left (MAP-012), so a style must not name a left or a right side.
// Write "start" and "end" instead, such as "margin-inline-start".

// One value, such as "1px" or "calc(1px + 2px)".
const value = String.raw`(?:[^\s()]|\((?:[^()]|\([^()]*\))*\))+`;
// Four values set the left and the right side apart. Up to three values keep them equal.
const fourValues = new RegExp(String.raw`^${value}(?:\s+${value}){3}$`);

/** @type {import("stylelint").Config} */
export default {
  rules: {
    "property-disallowed-list": [/(^|-)(left|right)(-|$)/i],
    "declaration-property-value-disallowed-list": {
      "/^(text-align|text-align-last|float|clear|justify-(content|items|self))$/i": [/\b(left|right)\b/i],
      "/^(margin|padding|inset|border-(width|style|color)|scroll-(margin|padding))$/i": [fourValues],
    },
  },
};
