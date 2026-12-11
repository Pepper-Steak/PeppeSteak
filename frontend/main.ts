/** Browser composition root. */
import "./src/presentation/ui/tokens/tokens.gen.css";
import React from "react";
import { createRoot } from "react-dom/client";
import { createApiUseCases } from "./src/bootstrap/createApiUseCases.ts";
import { App } from "./src/presentation/app/App.tsx";
import { createAppRouter } from "./src/presentation/app/routes.tsx";
import { createQueryClient } from "./src/presentation/query/queryClient.ts";

const bootstrap = (): void => {
  const container = document.querySelector("#root");
  if (container === null) {
    throw new Error("index.html に #root がありません。");
  }
  // TODO(#96): Backend の実行時設定から公開ホスト・ポートを受け取り、画面に注入する。
  const apiUseCases = createApiUseCases(globalThis.location.origin);
  const queryClient = createQueryClient();
  const router = createAppRouter(import.meta.env.BASE_URL);
  createRoot(container).render(
    React.createElement(
      React.StrictMode,
      undefined,
      React.createElement(App, { apiUseCases, queryClient, router }),
    ),
  );
};

bootstrap();
