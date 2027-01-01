import { family } from "./family";

/** A couple with one child, who has a partner. Both of these two have parents, and they have one child too. */
export const oneChild = family(
  { [-1]: ["Dina", "Emil", "Flora", "Gustav"], 0: ["Hana", "Ivo"], 1: ["Jonas"] },
  [
    ["Dina", "Emil"],
    ["Flora", "Gustav"],
    ["Hana", "Ivo"],
  ],
  [
    { of: ["Dina", "Emil"], are: ["Hana"] },
    { of: ["Flora", "Gustav"], are: ["Ivo"] },
    { of: ["Hana", "Ivo"], are: ["Jonas"] },
  ],
);
