import { family } from "./family";

/** Mark has four partners, and a child with each. One of the partners has a second partner too. */
export const fourPartners = family(
  { 0: ["Mark", "Nora", "Olga", "Paula", "Rita", "Simon"], 1: ["Tara", "Uma", "Viktor", "Walter", "Xenia"] },
  [
    ["Mark", "Nora"],
    ["Mark", "Olga"],
    ["Mark", "Paula"],
    ["Mark", "Rita"],
    ["Rita", "Simon"],
  ],
  [
    { of: ["Mark", "Nora"], are: ["Tara"] },
    { of: ["Mark", "Olga"], are: ["Uma"] },
    { of: ["Mark", "Paula"], are: ["Viktor"] },
    { of: ["Mark", "Rita"], are: ["Walter"] },
    { of: ["Rita", "Simon"], are: ["Xenia"] },
  ],
);
