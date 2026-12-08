// biome-ignore-all lint/security/noSecrets: 日本語の画面表示を検証する。
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { listenConsole, mockMe, ok } from "./consoleFixtures.ts";
import { mockApiJson } from "./mockApi.ts";
import { pendingOperation } from "./operationFixture.ts";
import { renderConsole } from "./renderApiContainer.tsx";

const historyPath = "/console/lender/operations";
const accepted = 202;
const conflict = 409;
const failedOperation = {
  ...pendingOperation,
  failure: { code: "operation.not_retryable", step: "power_on" },
  status: "failed",
} as const;
const mockCount = (): ReturnType<typeof mockMe> =>
  mockApiJson("get", "/admin/action-required", ok, { body: { items: [] } });

const applyFilters = (): void => {
  fireEvent.change(screen.getByRole("textbox", { name: "貸出 ID" }), {
    target: { value: "lending-1" },
  });
  fireEvent.change(screen.getByRole("combobox", { name: "状態" }), {
    target: { value: "failed" },
  });
  fireEvent.change(screen.getByRole("combobox", { name: "種類" }), {
    target: { value: "start_instance" },
  });
  fireEvent.click(screen.getByRole("button", { name: "絞り込む" }));
};

const openDetails = (): Promise<HTMLElement> => {
  fireEvent.click(screen.getByRole("button", { name: "詳細" }));
  return screen.findByRole("heading", { name: "処理の詳細" });
};

describe("処理履歴の照会", () => {
  it("貸出・状態・種類を絞り込み、詳細を取得する", async () => {
    const queries: URLSearchParams[] = [];
    const server = listenConsole(
      mockMe("owner"),
      mockCount(),
      mockApiJson("get", "/admin/operations", ok, {
        body: { items: [failedOperation] },
        inspect: (request: Request): void => {
          queries.push(new URL(request.url).searchParams);
        },
      }),
      mockApiJson("get", "/operations/{operationId}", ok, { body: failedOperation }),
    );
    try {
      renderConsole(historyPath);
      expect(await screen.findByRole("table", { name: "処理履歴" })).toBeDefined();
      applyFilters();
      expect(await screen.findByRole("table", { name: "処理履歴" })).toBeDefined();
      expect(Object.fromEntries(queries.at(-1) ?? [])).toStrictEqual({
        kind: "start_instance",
        lendingId: "lending-1",
        status: "failed",
      });
      expect(await openDetails()).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("再試行できない処理には再試行を出さない", async () => {
    const server = listenConsole(
      mockMe("owner"),
      mockCount(),
      mockApiJson("get", "/admin/operations", ok, { body: { items: [pendingOperation] } }),
    );
    try {
      renderConsole(historyPath);
      expect(await screen.findByRole("table", { name: "処理履歴" })).toBeDefined();
      expect(screen.queryByRole("button", { name: "再試行" })).toBeNull();
    } finally {
      server.close();
    }
  });
});

describe("処理の再試行", () => {
  it("再試行で冪等キーを使い、一覧を再取得する", async () => {
    let sentKey: string | undefined;
    let reads = 0;
    const server = listenConsole(
      mockMe("owner"),
      mockCount(),
      mockApiJson("get", "/admin/operations", ok, {
        body: { items: [failedOperation] },
        inspect: () => {
          reads += 1;
        },
      }),
      mockApiJson("get", "/operations/{operationId}", ok, { body: pendingOperation }),
      mockApiJson("post", "/operations/{operationId}/retry", accepted, {
        body: pendingOperation,
        inspect: (request: Request): void => {
          sentKey = request.headers.get("Idempotency-Key") ?? undefined;
        },
      }),
    );
    try {
      renderConsole(historyPath);
      fireEvent.click(await screen.findByRole("button", { name: "再試行" }));
      expect(await screen.findByRole("heading", { name: "処理の詳細" })).toBeDefined();
      expect(sentKey).toBeDefined();
      await waitFor(() => expect(reads).toBeGreaterThan(1));
    } finally {
      server.close();
    }
  });

  it("再試行の失敗を API コードから表示する", async () => {
    const retryError = "ほかの操作で更新されました。最新の状態を確認してください。";
    const server = listenConsole(
      mockMe("owner"),
      mockCount(),
      mockApiJson("get", "/admin/operations", ok, { body: { items: [failedOperation] } }),
      mockApiJson("post", "/operations/{operationId}/retry", conflict, {
        body: {
          code: "request.concurrent_update",
          status: conflict,
          title: "Conflict",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(historyPath);
      fireEvent.click(await screen.findByRole("button", { name: "再試行" }));
      expect(await screen.findByText(retryError)).toBeDefined();
    } finally {
      server.close();
    }
  });
});
