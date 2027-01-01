import { family } from "./family";

/** The example of KIN-029. Bob and the daughter of his brother are a couple. */
export const uncleAndNiece = family(
  { [-2]: ["Alice"], [-1]: ["Chen"], 0: ["Bob", "Nina"] },
  [["Bob", "Nina"]],
  [
    { of: ["Alice"], are: ["Bob", "Chen"] },
    { of: ["Chen"], are: ["Nina"] },
  ],
);
