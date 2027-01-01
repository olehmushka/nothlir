import { family } from "./family";

/** The family in ONT-027 with children for each of the three younger couples (KIN-002, KIN-022). */
export const twoFamiliesWithChildren = family(
  {
    [-1]: ["Alice", "Bob", "Kevin", "Elizabeth"],
    0: ["Ann", "Chen", "Antony", "Nicole", "David"],
    1: ["Leo", "Maya", "Omar", "Ruth"],
  },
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
    { of: ["Chen", "Nicole"], are: ["Maya"] },
    { of: ["Ann", "Antony"], are: ["Leo"] },
    { of: ["Ann", "David"], are: ["Omar", "Ruth"] },
  ],
);
