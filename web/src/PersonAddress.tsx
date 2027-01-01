import { Navigate, useParams } from "react-router";

import { centreName, chosenName } from "./treeAddress";

/** The address of a person opens the tree around them, with the panel (KIN-027). "Back" does not stop here. */
export function PersonAddress() {
  const { treeId = "", personId = "" } = useParams();
  const address = new URLSearchParams({ [centreName]: personId, [chosenName]: personId });
  return <Navigate to={`/trees/${treeId}?${address.toString()}`} replace />;
}
