import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./styles/global.css";
import App from "./App.tsx";
import { Providers } from "./app/providers.tsx";
import { enableMocking } from "./api/mocks";
import { setAuthHeaderProvider } from "./api/client";
import { getDemoAuthHeaders } from "./features/view/selection";

setAuthHeaderProvider(getDemoAuthHeaders);

void enableMocking().then(() => {
  createRoot(document.getElementById("root")!).render(
    <StrictMode>
      <Providers>
        <App />
      </Providers>
    </StrictMode>,
  );
});
