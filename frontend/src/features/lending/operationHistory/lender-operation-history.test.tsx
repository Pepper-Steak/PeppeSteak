import { fireEvent, screen, waitFor } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { pendingOperation } from "../../../testing/operationFixture.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const historyPath = "/console/lender/operations";
const accepted = 202;
const conflict = 409;
const unavailable = 503;
const failedOperation = {
  ...pendingOperation,
  failure: { code: "operation.not_retryable", step: "power_on" },
  status: "failed",
} as const;
const mockCount = (): ReturnType<typeof mockMe> =>
  mockApiJson("get", "/admin/action-required", ok, { body: { items: [] } });

const borrowerName = "借り手の表示名";
const vmName = "演習サーバー";
const lendingLabel = "借り手の表示名（期限 2030-12-08）";
const quota = { cpuCores: 2, instanceCount: 2, memoryMiB: 512, publicNameCount: 2, storageGiB: 32 };

const mountHistoryServer = (
  ...handlers: Parameters<typeof listenConsole>
): ReturnType<typeof listenConsole> =>
  listenConsole(
    mockMe("owner"),
    mockCount(),
    mockApiJson("get", "/admin/users", ok, {
      body: {
        items: [
          {
            displayName: borrowerName,
            externalIdentities: [],
            id: pendingOperation.borrower.id,
            role: "borrower",
          },
        ],
      },
    }),
    mockApiJson("get", "/admin/organizations", ok, { body: { items: [] } }),
    mockApiJson("get", "/admin/lendings", ok, {
      body: {
        items: [
          {
            borrower: pendingOperation.borrower,
            expiresAt: "2030-12-08T00:00:00Z",
            id: pendingOperation.lendingId,
            limits: quota,
            status: "active",
            usage: quota,
          },
        ],
      },
    }),
    mockApiJson("get", "/admin/lendings/{lendingId}/instances", ok, {
      body: {
        items: [
          {
            borrower: pendingOperation.borrower,
            createdAt: pendingOperation.createdAt,
            desiredState: "running",
            id: pendingOperation.target.id,
            keyLookupEnabled: true,
            lendingId: pendingOperation.lendingId,
            lifecycle: "ready",
            name: vmName,
            observedAt: pendingOperation.updatedAt,
            observedState: "running",
            sizeId: "small",
            templateId: "tutorial",
          },
        ],
      },
    }),
    ...handlers,
  );

const applyFilters = async (): Promise<void> => {
  await screen.findByRole("option", { name: lendingLabel });
  fireEvent.change(screen.getByRole("combobox", { name: "貸出" }), {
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
    const server = mountHistoryServer(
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
      await applyFilters();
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

  it("実名を一覧に出し、ID は処理の詳細にだけ出す", async () => {
    const server = mountHistoryServer(
      mockApiJson("get", "/admin/operations", ok, { body: { items: [failedOperation] } }),
      mockApiJson("get", "/operations/{operationId}", ok, { body: failedOperation }),
    );
    try {
      renderConsole(historyPath);
      expect(await screen.findByText(vmName)).toBeDefined();
      expect(screen.getAllByText(borrowerName)).toHaveLength(2);
      expect(screen.queryByText("対象 ID: vm-1")).toBeNull();
      expect(await openDetails()).toBeDefined();
      expect(screen.getByText("対象 ID: vm-1")).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("再試行できない処理には再試行を出さない", async () => {
    const server = mountHistoryServer(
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
    const server = mountHistoryServer(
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
    const server = mountHistoryServer(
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

const assertRetriedKey = async (
  server: ReturnType<typeof listenConsole>,
  capture: (request: Request) => void,
): Promise<void> => {
  renderConsole(historyPath);
  fireEvent.click(await screen.findByRole("button", { name: "再試行" }));
  await screen.findByText("サーバーで問題が起きました。");
  server.use(
    mockApiJson("post", "/operations/{operationId}/retry", accepted, {
      body: pendingOperation,
      inspect: capture,
    }),
  );
  fireEvent.click(screen.getByRole("button", { name: "再試行" }));
};

describe("再試行の不確定な応答", () => {
  it("503 の後に同じ冪等キーで再送する", async () => {
    const keys: (string | null)[] = [];
    const capture = (request: Request): void => {
      keys.push(request.headers.get("Idempotency-Key"));
    };
    const url = "/operations/{operationId}/retry";
    const server = mountHistoryServer(
      mockApiJson("get", "/admin/operations", ok, { body: { items: [failedOperation] } }),
      mockApiJson("get", "/operations/{operationId}", ok, { body: pendingOperation }),
      mockApiJson("post", url, unavailable, {
        body: { code: "internal", status: unavailable, title: "Unavailable", type: "about:blank" },
        inspect: capture,
      }),
    );
    try {
      await assertRetriedKey(server, capture);
      await waitFor(() => expect(keys).toHaveLength(2));
      expect(keys[0]).toStrictEqual(expect.any(String));
      expect(keys[1]).toBe(keys[0]);
    } finally {
      server.close();
    }
  });
});

/** 再試行が 503 になった後、処理がまた止まって一覧が更新されてから、もう一度再試行する。 */
const retryAfterRefail = async (
  server: ReturnType<typeof listenConsole>,
  capture: (request: Request) => void,
): Promise<void> => {
  renderConsole(historyPath);
  fireEvent.click(await screen.findByRole("button", { name: "再試行" }));
  await screen.findByText("サーバーで問題が起きました。");
  const refailed = { ...failedOperation, updatedAt: "2026-12-01T00:00:00Z" };
  server.use(
    mockApiJson("get", "/admin/operations", ok, { body: { items: [refailed] } }),
    mockApiJson("post", "/operations/{operationId}/retry", accepted, {
      body: pendingOperation,
      inspect: capture,
    }),
  );
  await applyFilters();
  fireEvent.click(await screen.findByRole("button", { name: "再試行" }));
};

describe("再試行の後に処理が更新された場合", () => {
  it("一覧で更新された処理は、新しい冪等キーで再試行する", async () => {
    const keys: (string | null)[] = [];
    const capture = (request: Request): void => {
      keys.push(request.headers.get("Idempotency-Key"));
    };
    const url = "/operations/{operationId}/retry";
    const server = mountHistoryServer(
      mockApiJson("get", "/admin/operations", ok, { body: { items: [failedOperation] } }),
      mockApiJson("get", "/operations/{operationId}", ok, { body: pendingOperation }),
      mockApiJson("post", url, unavailable, {
        body: { code: "internal", status: unavailable, title: "Unavailable", type: "about:blank" },
        inspect: capture,
      }),
    );
    try {
      await retryAfterRefail(server, capture);
      await waitFor(() => expect(keys).toHaveLength(2));
      expect(keys[1]).toStrictEqual(expect.any(String));
      expect(keys[1]).not.toBe(keys[0]);
    } finally {
      server.close();
    }
  });
});
