import { family } from "./family";

/** Two people are adoptive parents of each other. ONT-022 allows this circle. */
export const adoptedByEachOther = family(
  { 0: ["Yana", "Zeno"] },
  [],
  [
    { of: ["Yana"], are: ["Zeno"], kind: "adoptive" },
    { of: ["Zeno"], are: ["Yana"], kind: "adoptive" },
  ],
);
