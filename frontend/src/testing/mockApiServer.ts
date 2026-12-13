import { cleanup } from "@testing-library/react";
import type { HttpHandler } from "msw/http";
import { setupServer } from "msw/node";
import { releaseRenderedApps } from "./renderApiContainer.tsx";

export interface MockApiServer {
  readonly use: (...handlers: HttpHandler[]) => void;
  /** 画面を外してキャッシュを捨ててから、モック API を閉じる。 */
  readonly close: () => void;
}

/** 未定義の要求をエラーにするモック API を起動する。画面を描くテストはこれを使う。 */
export const listenMockApi = (...handlers: HttpHandler[]): MockApiServer => {
  const server = setupServer(...handlers);
  server.listen({ onUnhandledFrame: "error" });
  return {
    close: (): void => {
      cleanup();
      releaseRenderedApps();
      server.close();
    },
    use: (...next: HttpHandler[]): void => {
      server.use(...next);
    },
  };
};
