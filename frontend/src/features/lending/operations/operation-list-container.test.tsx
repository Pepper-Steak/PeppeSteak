import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HttpHandler } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok, personal } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { pendingOperation } from "../../../testing/operationFixture.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

type Operation = components["schemas"]["Operation"];
const route = "/console/borrower/operations";
const listPath = "/borrowers/{borrowerId}/operations";
const operationPath = "/operations/{operationId}";
const retryPath = "/operations/{operationId}/retry";
const accepted = 202;
const unavailable = 503;
const failureMessage = "操作履歴を取得できませんでした。";
const failureCode = "test.operation_failed";
const failure: NonNullable<Operation["failure"]> = { code: failureCode, step: "power_on" };
const retryLabel = "再試行";
const vmLinkLabel = "VM（vm-1）";
const startFailed: Operation = {
  ...pendingOperation,
  borrower: { id: personal.id, kind: personal.kind },
  failure,
  requestedBy: personal.id,
  status: "failed",
  steps: [{ name: "power_on", status: "failed" }],
};
const startSucceeded: Operation = {
  ...pendingOperation,
  borrower: startFailed.borrower,
  requestedBy: personal.id,
  status: "succeeded",
  steps: [{ name: "power_on", status: "succeeded" }],
};

const mockList = (items: Operation[]): HttpHandler =>
  mockApiJson("get", listPath, ok, { body: { items } });

const startRetryScenario = (): {
  server: ReturnType<typeof listenConsole>;
  requests: Request[];
} => {
  const requests: Request[] = [];
  const server = listenConsole(
    mockMe(),
    mockList([startFailed]),
    mockApiJson("get", operationPath, ok, { body: startSucceeded }),
    mockApiJson("post", retryPath, accepted, {
      body: startSucceeded,
      inspect: (request: Request): void => {
        requests.push(request);
        server.use(mockList([startSucceeded]));
      },
    }),
  );
  return { requests, server };
};

describe("借り手の操作履歴のAPI連携", () => {
  it("打ち切られた操作の失敗理由は残し、再試行ボタンは出さない", async () => {
    const server = listenConsole(mockMe(), mockList([{ ...startFailed, status: "canceled" }]));
    try {
      renderConsole(route);
      expect(await screen.findByText(failureCode)).toBeDefined();
      expect(screen.queryByRole("button", { name: retryLabel })).toBeNull();
    } finally {
      server.close();
    }
  });

  it("失敗した操作を同じIDで再試行し、履歴を増やさず完了を表示する", async () => {
    const { requests, server } = startRetryScenario();
    try {
      renderConsole(route);
      await userEvent.setup().click(await screen.findByRole("button", { name: retryLabel }));
      expect(await screen.findByText("完了", { exact: true })).toBeDefined();
      expect(requests.map(({ url }) => new URL(url).pathname)).toStrictEqual([
        "/api/v1/operations/operation-1/retry",
      ]);
      expect(screen.getAllByRole("link", { name: vmLinkLabel })).toHaveLength(1);
      expect(screen.queryByRole("button", { name: retryLabel })).toBeNull();
    } finally {
      server.close();
    }
  });

  it("履歴の取得失敗を出し、再試行の正常応答が0件なら空の一覧に戻る", async () => {
    const server = listenConsole(
      mockMe(),
      mockApiJson("get", listPath, unavailable, {
        body: {
          code: "test.unavailable",
          status: unavailable,
          title: "Unavailable",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(route);
      expect((await screen.findByRole("alert")).textContent).toContain(failureMessage);
      server.use(mockList([]));
      await userEvent.setup().click(screen.getByRole("button", { name: retryLabel }));
      expect(await screen.findByText("操作履歴はありません。")).toBeDefined();
      expect(screen.queryByText(failureMessage)).toBeNull();
    } finally {
      server.close();
    }
  });
});
