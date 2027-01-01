import { family } from "./family";

/** The family in ONT-027. Two families are joined more than once. */
export const twoFamilies = family(
  { [-1]: ["Alice", "Bob", "Kevin", "Elizabeth"], 0: ["Ann", "Chen", "Antony", "Nicole", "David"] },
  [
    ["Alice", "Bob"],
    ["Kevin", "Elizabeth"],
    ["Chen", "Nicole"],
    ["Ann", "Antony"],
    ["Ann", "David"],
  ],
  [
    { of: ["Alice", "Bob"], are: ["Chen", "Ann"] },
    { of: ["Kevin", "Elizabeth"], are: ["Antony", "Nicole"] },
  ],
);
