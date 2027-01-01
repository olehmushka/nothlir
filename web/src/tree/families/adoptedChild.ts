import { family } from "./family";

/** Lena has birth parents and adoptive parents. Her brother Milan has only the birth parents. */
export const adoptedChild = family(
  { [-1]: ["Karl", "Julia", "Norbert", "Olena"], 0: ["Lena", "Milan", "Pavlo"] },
  [
    ["Karl", "Julia"],
    ["Norbert", "Olena"],
  ],
  [
    { of: ["Karl", "Julia"], are: ["Lena", "Milan"] },
    { of: ["Norbert", "Olena"], are: ["Lena"], kind: "adoptive" },
    { of: ["Norbert", "Olena"], are: ["Pavlo"] },
  ],
);
