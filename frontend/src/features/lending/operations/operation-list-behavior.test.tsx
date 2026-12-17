import { act, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HttpHandler } from "msw/http";
import { describe, expect, it, vi } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { activeRefetchIntervalMs } from "../../../lib/refetchWhile.ts";
import { listenConsole, mockMe, ok, personal } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { pendingOperation } from "../../../testing/operationFixture.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

type Operation = components["schemas"]["Operation"];
const route = "/console/borrower/operations";
const listPath = "/borrowers/{borrowerId}/operations";
const failureCode = "test.operation_failed";
const retryLabel = "再試行";
const waitingNotice = "所要時間の目安: 1〜2 分";
const pending: Operation = {
  ...pendingOperation,
  borrower: { id: personal.id, kind: personal.kind },
  requestedBy: personal.id,
};
const failed: Operation = {
  ...pending,
  failure: { code: failureCode, step: "power_on" },
  status: "failed",
  steps: [{ name: "power_on", status: "failed" }],
};
const completed: Operation = {
  ...pending,
  status: "succeeded",
  steps: [{ name: "power_on", status: "succeeded" }],
};

const mockList = (item: Operation, inspect: () => void = (): void => undefined): HttpHandler =>
  mockApiJson("get", listPath, ok, { body: { items: [item] }, inspect });

describe("借り手の操作履歴に表示する操作", () => {
  it("失敗した貸出操作でも借り手に再試行ボタンを出さない", async () => {
    const lending: Operation = {
      ...failed,
      kind: "terminate_lending",
      target: { id: failed.lendingId, type: "lending" },
    };
    const server = listenConsole(mockMe(), mockList(lending));
    try {
      renderConsole(route);
      expect(await screen.findByText(failureCode)).toBeDefined();
      expect(screen.queryByRole("button", { name: retryLabel })).toBeNull();
    } finally {
      server.close();
    }
  });

  it("失敗した操作のIDと失敗箇所を相談用にコピーする", async () => {
    const server = listenConsole(mockMe(), mockList(failed));
    const user = userEvent.setup();
    const write = vi.spyOn(navigator.clipboard, "writeText").mockResolvedValue();
    try {
      renderConsole(route);
      await user.click(await screen.findByRole("button", { name: "相談用にコピー" }));
      const content = within(screen.getByRole("main"));
      expect(await content.findByText("相談用の情報をコピーしました。")).toBeDefined();
      expect(write).toHaveBeenCalledWith(
        expect.stringContaining(
          "操作 ID: operation-1\n種類: start_instance\n状態: failed\n失敗箇所: power_on",
        ),
      );
    } finally {
      write.mockRestore();
      server.close();
    }
  });
});

const openPendingHistory = async (): Promise<void> => {
  renderConsole(route);
  await screen.findByText(waitingNotice);
};

const advanceRefetch = async (): Promise<void> => {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(activeRefetchIntervalMs);
  });
};

const startRefetchScenario = (): {
  pendingRead: ReturnType<typeof vi.fn<() => void>>;
  completedRead: ReturnType<typeof vi.fn<() => void>>;
  server: ReturnType<typeof listenConsole>;
} => {
  vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
  const pendingRead = vi.fn<() => void>();
  const completedRead = vi.fn<() => void>();
  const server = listenConsole(mockMe(), mockList(pending, pendingRead));
  return { completedRead, pendingRead, server };
};

describe("借り手の操作履歴の自動再取得", () => {
  it("進行中は再取得し、処理が完了したら再取得を止める", async () => {
    const { completedRead, pendingRead, server } = startRefetchScenario();
    try {
      await openPendingHistory();
      server.use(mockList(completed, completedRead));
      await advanceRefetch();
      expect(await screen.findByText("完了", { exact: true })).toBeDefined();
      await advanceRefetch();
      expect([pendingRead.mock.calls.length, completedRead.mock.calls.length]).toStrictEqual([
        1, 1,
      ]);
    } finally {
      server.close();
      vi.useRealTimers();
    }
  });
});
