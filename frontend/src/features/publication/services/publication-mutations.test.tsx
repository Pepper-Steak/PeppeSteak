import { fireEvent, screen } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import { listenConsole } from "../../../testing/consoleFixtures.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";
import {
  expectedInput,
  type LifecycleState,
  lifecycle,
  maxTestWaitMs,
  ownerApi,
  pagePath,
  register,
} from "./publicationOperationFixture.ts";

const lifecycleTimeoutMs = 15_000;

const failFirstRegistration = (state: LifecycleState): HttpHandler => {
  const unavailable = 503;
  return http.post(
    `${ownerApi}/endpoints`,
    ({ request }) => {
      state.keys.push(request.headers.get("Idempotency-Key") ?? "");
      return HttpResponse.json({}, { status: unavailable });
    },
    { once: true },
  );
};

const verifyLifecycle = async (): Promise<void> => {
  renderConsole(pagePath);
  await register();
  await screen.findByText("公開サービスが利用可能になりました。", {}, { timeout: maxTestWaitMs });
  fireEvent.click(await screen.findByRole("button", { name: "demo を解除" }));
  await screen.findByText("公開を解除しました。");
  fireEvent.click(await screen.findByRole("button", { name: "元に戻す" }));
  await screen.findByText("公開サービスが利用可能になりました。", {}, { timeout: maxTestWaitMs });
};

const verifyResubmission = async (): Promise<void> => {
  renderConsole(pagePath);
  await register();
  await screen.findByText("サーバーから予期しない応答が返りました。");
  fireEvent.click(screen.getByRole("button", { name: "公開を登録" }));
  await screen.findByText("公開サービスが利用可能になりました。", {}, { timeout: maxTestWaitMs });
};

describe("公開画面", () => {
  it(
    "登録・進捗照会・解除・保留確認・再登録を行う",
    async () => {
      const state: LifecycleState = { keys: [], state: "empty", submitted: [] };
      const server = listenConsole(...lifecycle(state));
      try {
        await verifyLifecycle();
        expect(state.submitted).toStrictEqual([expectedInput, expectedInput]);
        expect(state.keys).not.toContain("");
        expect(new Set(state.keys).size).toBe(state.keys.length);
      } finally {
        server.close();
      }
    },
    lifecycleTimeoutMs,
  );

  it("通信の結果が不明なら、同じ公開依頼は前回の冪等キーで送る", async () => {
    const state: LifecycleState = { keys: [], state: "empty", submitted: [] };
    const server = listenConsole(...lifecycle(state));
    server.use(failFirstRegistration(state));
    try {
      await verifyResubmission();
      const [first] = state.keys;
      expect(first).toBeTruthy();
      expect(state.keys).toStrictEqual([first, first]);
    } finally {
      server.close();
    }
  });
});
