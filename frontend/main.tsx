/** Browser composition root. */
import "./src/components/ui/tokens/tokens.gen.css";
import React from "react";
import { createRoot } from "react-dom/client";
import { App } from "./src/app/App.tsx";
import { createQueryClient } from "./src/app/queryClient.ts";
import { createAppRouter } from "./src/app/routes.tsx";

const bootstrap = (): void => {
  const container = document.querySelector("#root");
  if (container === null) {
    throw new Error("index.html に #root がありません。");
  }
  const queryClient = createQueryClient();
  const router = createAppRouter(import.meta.env.BASE_URL);
  createRoot(container).render(
    React.createElement(
      React.StrictMode,
      undefined,
      React.createElement(App, { queryClient, router }),
    ),
  );
};

bootstrap();
