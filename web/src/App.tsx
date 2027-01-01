import { QueryClientProvider } from "@tanstack/react-query";
import { useState } from "react";
import { BrowserRouter, Route, Routes } from "react-router";

import { DeletedPeoplePage } from "./DeletedPeoplePage";
import { FirstPage } from "./FirstPage";
import { Frame } from "./Frame";
import { LanguageProvider } from "./LanguageProvider";
import { NewPersonPage } from "./NewPersonPage";
import { NewTreePage } from "./NewTreePage";
import { NotFoundPage } from "./NotFoundPage";
import { PeoplePage } from "./PeoplePage";
import { PersonAddress } from "./PersonAddress";
import { TreePage } from "./TreePage";
import { newQueryClient } from "./trees";
import { TreeSettingsPage } from "./TreeSettingsPage";

export function App() {
  const [queryClient] = useState(newQueryClient);

  return (
    <QueryClientProvider client={queryClient}>
      <LanguageProvider>
        <BrowserRouter>
          <Routes>
            <Route element={<Frame />}>
              <Route index element={<FirstPage />} />
              <Route path="trees/new" element={<NewTreePage />} />
              <Route path="trees/:treeId" element={<TreePage />} />
              <Route path="trees/:treeId/settings" element={<TreeSettingsPage />} />
              <Route path="trees/:treeId/people" element={<PeoplePage />} />
              <Route path="trees/:treeId/people/new" element={<NewPersonPage />} />
              <Route path="trees/:treeId/people/deleted" element={<DeletedPeoplePage />} />
              <Route path="trees/:treeId/people/:personId" element={<PersonAddress />} />
              <Route path="*" element={<NotFoundPage />} />
            </Route>
          </Routes>
        </BrowserRouter>
      </LanguageProvider>
    </QueryClientProvider>
  );
}
