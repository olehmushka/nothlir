import { family } from "./family";

/** Five brothers and sisters. Two of them have partners, and one has a child without a partner. */
export const brothersAndSisters = family(
  { [-1]: ["Petra", "Quentin"], 0: ["Anton", "Bella", "Clara", "Dmytro", "Eva", "Felix", "Greta"], 1: ["Hugo", "Iris"] },
  [
    ["Petra", "Quentin"],
    ["Bella", "Felix"],
    ["Dmytro", "Greta"],
  ],
  [
    { of: ["Petra", "Quentin"], are: ["Anton", "Bella", "Clara", "Dmytro", "Eva"] },
    { of: ["Clara"], are: ["Hugo"] },
    { of: ["Bella", "Felix"], are: ["Iris"] },
  ],
);
