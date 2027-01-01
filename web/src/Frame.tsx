import { useLayoutEffect } from "react";
import { RouterProvider } from "react-aria-components";
import { Link, NavigationType, Outlet, useLocation, useMatch, useNavigate, useNavigationType } from "react-router";

import { applicationName } from "./applicationName";
import { LanguageSelect } from "./LanguageSelect";
import { ServerState } from "./ServerState";
import { TreeLine } from "./TreeLine";
import "./Frame.css";

/** The part that all pages share. The router puts the current page in the middle. */
export function Frame() {
  const navigate = useNavigate();
  useStartAtTop();
  const treeId = useTreeInAddress();
  const isTreePage = useMatch("/trees/:treeId") !== null && treeId !== undefined;

  return (
    // The links inside the controls of React Aria open a page in the same way as all other links.
    <RouterProvider navigate={(path) => void navigate(path)}>
      <div className={isTreePage ? "frame tree-frame" : "frame"}>
        <header>
          <Link to="/" className="application-name">
            {applicationName}
          </Link>
          {treeId !== undefined && <TreeLine treeId={treeId} isHeading={isTreePage} />}
          <LanguageSelect />
        </header>
        <main>
          <Outlet />
        </main>
        <footer>
          <ServerState />
        </footer>
      </div>
    </RouterProvider>
  );
}

/** Gives the tree that the current page belongs to. */
function useTreeInAddress() {
  const treeId = useMatch("/trees/:treeId/*")?.params.treeId;
  // This is the address of the form for a new tree.
  return treeId === "new" ? undefined : treeId;
}

/** Shows a new page from its top, also after a long list. For "back", the browser finds the old place by itself. */
function useStartAtTop() {
  const { pathname } = useLocation();
  const navigationType = useNavigationType();

  useLayoutEffect(() => {
    if (navigationType !== NavigationType.Pop) {
      document.documentElement.scrollTop = 0;
    }
  }, [pathname, navigationType]);
}
