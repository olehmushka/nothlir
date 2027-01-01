import { useLayoutEffect } from "react";
import { RouterProvider } from "react-aria-components";
import { Link, NavigationType, Outlet, useLocation, useNavigate, useNavigationType } from "react-router";

import { applicationName } from "./applicationName";
import { LanguageSelect } from "./LanguageSelect";
import { ServerState } from "./ServerState";
import "./Frame.css";

/** The part that all pages share. The router puts the current page in the middle. */
export function Frame() {
  const navigate = useNavigate();
  useStartAtTop();

  return (
    // The links inside the controls of React Aria open a page in the same way as all other links.
    <RouterProvider navigate={(path) => void navigate(path)}>
      <div className="frame">
        <header>
          <Link to="/" className="application-name">
            {applicationName}
          </Link>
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
