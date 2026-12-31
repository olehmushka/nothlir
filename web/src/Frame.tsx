import { Link, Outlet } from "react-router";

import { applicationName } from "./applicationName";
import { LanguageSelect } from "./LanguageSelect";
import { ServerState } from "./ServerState";
import "./Frame.css";

/** The part that all pages share. The router puts the current page in the middle. */
export function Frame() {
  return (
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
  );
}
