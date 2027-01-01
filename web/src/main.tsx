import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import { App } from "./App";
// The fonts are part of the build, so the browser asks no other server for them. The pages use only
// these two weights.
import "@fontsource/ibm-plex-sans/400.css";
import "@fontsource/ibm-plex-sans/600.css";
import "@fontsource/ibm-plex-sans-hebrew/400.css";
import "@fontsource/ibm-plex-sans-hebrew/600.css";
import "./theme.css";
import "./base.css";
import "./controls.css";

const root = document.getElementById("root");
if (root === null) {
  throw new Error("index.html has no element with the id root");
}

createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
