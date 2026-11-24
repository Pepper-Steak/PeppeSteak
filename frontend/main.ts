/**
 * ブラウザ側の composition root。
 * src/application のユースケースに src/infrastructure の adapter を注入し、
 * src/presentation の UI を起動する入口。業務ルールはここに置かない。
 */
// biome-ignore lint/correctness/noUnresolvedImports: @types/react は namespace の const で StrictMode を出しており、Biome 2.6 がそれを解決できない（tsc は通る）。
import { createElement, StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./src/presentation/app/App.tsx";
import { createAppRouter } from "./src/presentation/app/routes.tsx";

const bootstrap = (): void => {
  const container = document.querySelector("#root");
  if (container === null) {
    throw new Error("index.html に #root がありません。");
  }
  const router = createAppRouter(import.meta.env.BASE_URL);
  createRoot(container).render(createElement(StrictMode, null, createElement(App, { router })));
};

bootstrap();
