import { BrowserRouter, Route, Routes } from "react-router";

import { FirstPage } from "./FirstPage";
import { Frame } from "./Frame";
import { LanguageProvider } from "./LanguageProvider";
import { NotFoundPage } from "./NotFoundPage";

export function App() {
  return (
    <LanguageProvider>
      <BrowserRouter>
        <Routes>
          <Route element={<Frame />}>
            <Route index element={<FirstPage />} />
            <Route path="*" element={<NotFoundPage />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </LanguageProvider>
  );
}
