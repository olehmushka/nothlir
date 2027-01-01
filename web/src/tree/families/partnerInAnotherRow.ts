import { family } from "./family";

/** Yuri was the husband of Zlata, and later of her mother Sofia. So Sofia and Yuri can't be in one row (KIN-029). */
export const partnerInAnotherRow = family(
  { [-1]: ["Oskar", "Renata"], 0: ["Roman", "Sofia", "Taras", "Ulas"], 1: ["Yuri", "Zlata"] },
  [
    ["Oskar", "Renata"],
    ["Yuri", "Zlata"],
    ["Sofia", "Yuri"],
  ],
  [
    { of: ["Oskar", "Renata"], are: ["Roman", "Sofia", "Taras", "Ulas"] },
    { of: ["Sofia"], are: ["Zlata"] },
  ],
);
