/** The part of the address of a tree with the person in the middle. */
export const centreName = "around";

/** The part of the address of a tree with the chosen person, whom the panel shows (KIN-027). */
export const chosenName = "person";

/** Goes with the link to the form for the first person of an empty tree. After saving, the tree opens around them. */
export const firstPersonState = { isFirstPerson: true };

export function isForFirstPerson(state: unknown): boolean {
  return typeof state === "object" && state !== null && "isFirstPerson" in state;
}
