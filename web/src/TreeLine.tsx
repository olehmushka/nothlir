import { FormattedMessage, useIntl } from "react-intl";
import { NavLink } from "react-router";

import { NameText } from "./NameText";
import { useTree } from "./trees";

interface Props {
  treeId: string;
  /** The main page of the tree has no other heading than the name of the tree. */
  isHeading: boolean;
}

/** The name of a tree and its three tabs, for the line at the top of the window. Without a tree, there is nothing. */
export function TreeLine({ treeId, isHeading }: Props) {
  const intl = useIntl();
  const { data: tree } = useTree(treeId);
  const Title = isHeading ? "h1" : "p";

  if (tree === undefined) {
    return null;
  }
  return (
    <>
      <Title className="tree-title">
        <NameText>{tree.name}</NameText>
      </Title>
      <nav className="tree-tabs" aria-label={intl.formatMessage({ id: "tree.tabs" })}>
        {/* "end" means that this tab is not the current one on the pages below it. */}
        <NavLink to={`/trees/${tree.id}`} end>
          <FormattedMessage id="tree.family" />
        </NavLink>
        <NavLink to={`/trees/${tree.id}/people`}>
          <FormattedMessage id="people.heading" />
        </NavLink>
        <NavLink to={`/trees/${tree.id}/settings`}>
          <FormattedMessage id="tree.settings" />
        </NavLink>
      </nav>
    </>
  );
}
