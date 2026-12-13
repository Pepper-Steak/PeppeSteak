// biome-ignore-all lint/security/noSecrets: 日本語の画面表示と合成データの検証。
import { fireEvent, screen, waitFor } from "@testing-library/react";
import type { HttpHandler } from "msw/http";
import { describe, expect, it, vi } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { pendingOperation } from "../../../testing/operationFixture.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const path = "/console/lender/borrowers";
const name = "Test Borrower";
const settings = "Test Borrower の設定";
const postPause = "/admin/lendings/{lendingId}/pause";
const deleteInstance = "/admin/instances/{instanceId}";
const accepted = 202;
const unauthorized = 401;
const unavailable = 503;
const quota = {
  cpuCores: 2,
  instanceCount: 1,
  memoryMiB: 1024,
  publicNameCount: 1,
  storageGiB: 32,
};
const record: components["schemas"]["Lending"] = {
  borrower: { id: "test-user", kind: "user" },
  expiresAt: "2030-12-08T00:00:00Z",
  id: "lending-1",
  limits: quota,
  status: "active",
  usage: quota,
};
const vm: components["schemas"]["Instance"] = {
  borrower: record.borrower,
  createdAt: record.expiresAt,
  desiredState: "stopped",
  id: "vm-1",
  keyLookupEnabled: false,
  lendingId: record.id,
  lifecycle: "ready",
  name: "example-vm",
  // biome-ignore lint/nursery/noNull: API は観測時刻がなければ null を返す。
  observedAt: null,
  observedState: "stopped",
  sizeId: "size-1",
  templateId: "template-1",
};
const handlers = (lending: components["schemas"]["Lending"]): readonly HttpHandler[] => [
  mockMe("owner"),
  mockApiJson("get", "/admin/action-required", ok, { body: { items: [] } }),
  mockApiJson("get", "/admin/lendings", ok, { body: { items: [lending] } }),
  mockApiJson("get", "/admin/lendings/{lendingId}", ok, { body: lending }),
  mockApiJson("get", "/admin/lendings/{lendingId}/instances", ok, { body: { items: [vm] } }),
  mockApiJson("get", "/admin/users", ok, {
    body: {
      items: [{ displayName: name, externalIdentities: [], id: "test-user", role: "borrower" }],
    },
  }),
  mockApiJson("get", "/admin/organizations", ok, { body: { items: [] } }),
  mockApiJson("get", "/catalog/sizes", ok, {
    body: {
      items: [{ id: vm.sizeId, name: "Test size", cpuCores: 2, memoryMiB: 1024, storageGiB: 32 }],
    },
  }),
];
const complete: components["schemas"]["Operation"] = { ...pendingOperation, status: "succeeded" };

describe("借り手一覧の操作", () => {
  it("利用量を表示し、開いた貸出の一時停止を追う", async () => {
    const pause = vi.fn();
    const server = listenConsole(
      ...handlers(record),
      mockApiJson("post", postPause, accepted, {
        body: { ...complete, kind: "pause_lending" },
        inspect: pause,
      }),
    );
    try {
      renderConsole(path);
      expect(await screen.findByText("貸出中", { exact: true })).toBeDefined();
      fireEvent.click(screen.getByRole("button", { name: settings }));
      fireEvent.click(await screen.findByRole("button", { name: "貸出を一時停止" }));
      expect(await screen.findByText("操作が完了しました。")).toBeDefined();
      expect(pause).toHaveBeenCalledTimes(1);
    } finally {
      server.close();
    }
  });
});

const openDiskConfirmation = async (): Promise<void> => {
  renderConsole(path);
  fireEvent.click(await screen.findByRole("button", { name: settings }));
  fireEvent.click(await screen.findByRole("button", { name: "example-vm のディスクを削除" }));
};

const assertDiskCopy = (): void => {
  screen.getByText("残るもの");
  screen.getByText(
    "ディスク 32 GiB（VM example-vm のデータ、構成サイズ）。このデータは元に戻せません。",
  );
};

describe("終了済み貸出の残ディスク", () => {
  it("確認を押すまでは削除を送らない", async () => {
    const sent = vi.fn();
    const server = listenConsole(
      ...handlers({ ...record, status: "terminated" }),
      mockApiJson("delete", deleteInstance, accepted, {
        body: { ...complete, kind: "delete_instance" },
        inspect: sent,
      }),
    );
    try {
      await openDiskConfirmation();
      assertDiskCopy();
      expect(sent).not.toHaveBeenCalled();
      fireEvent.click(screen.getByRole("button", { name: "ディスクを削除" }));
      await screen.findByText("操作が完了しました。");
      expect(sent).toHaveBeenCalledTimes(1);
    } finally {
      server.close();
    }
  });
});

describe("貸出終了への導線", () => {
  it("詳細から貸出終了画面へ移動できる", async () => {
    const server = listenConsole(...handlers(record));
    try {
      renderConsole(path);
      fireEvent.click(await screen.findByRole("button", { name: settings }));
      const link = await screen.findByRole("link", { name: "貸出を終了" });
      expect(link.getAttribute("href")).toBe("/console/lender/borrowers/lending-1/end");
    } finally {
      server.close();
    }
  });
});

describe("貸出操作の認証切れ", () => {
  it("一時停止の 401 はログインを案内する", async () => {
    const server = listenConsole(
      ...handlers(record),
      mockApiJson("post", postPause, unauthorized, {
        body: {
          code: "auth.unauthenticated",
          status: unauthorized,
          title: "Unauthorized",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(path);
      fireEvent.click(await screen.findByRole("button", { name: settings }));
      fireEvent.click(await screen.findByRole("button", { name: "貸出を一時停止" }));
      expect(await screen.findByRole("heading", { name: "ログインが必要です" })).toBeDefined();
    } finally {
      server.close();
    }
  });
});

const openSettings = async (): Promise<void> => {
  renderConsole(path);
  fireEvent.click(await screen.findByRole("button", { name: settings }));
  await screen.findByText("example-vm");
};
const queryButton = (label: string): HTMLElement | null =>
  screen.queryByRole("button", { name: label });

describe("貸出の状態ごとの操作", () => {
  it.each([
    ["active", { delete: false, pause: true, resume: false }],
    ["paused", { delete: false, pause: false, resume: true }],
    ["terminating", { delete: false, pause: false, resume: false }],
    ["terminated", { delete: true, pause: false, resume: false }],
  ] as const)("%s では許された操作だけを出す", async (status, shown) => {
    const server = listenConsole(...handlers({ ...record, status }));
    try {
      await openSettings();
      expect(queryButton("貸出を一時停止") !== null).toBe(shown.pause);
      expect(queryButton("貸出を再開") !== null).toBe(shown.resume);
      expect(queryButton("example-vm のディスクを削除") !== null).toBe(shown.delete);
    } finally {
      server.close();
    }
  });
});

const pauseThenRetry = async (
  server: ReturnType<typeof listenConsole>,
  capture: (request: Request) => void,
): Promise<void> => {
  await openSettings();
  fireEvent.click(screen.getByRole("button", { name: "貸出を一時停止" }));
  const retry = await screen.findByRole("button", { name: "再試行" });
  server.use(
    mockApiJson("post", postPause, accepted, {
      body: { ...complete, kind: "pause_lending" },
      inspect: capture,
    }),
  );
  fireEvent.click(retry);
};

describe("貸出操作の再試行", () => {
  it("応答が不明な失敗の後は、同じ冪等キーで送り直す", async () => {
    const keys: (string | null)[] = [];
    const capture = (request: Request): void => {
      keys.push(request.headers.get("Idempotency-Key"));
    };
    const server = listenConsole(
      ...handlers(record),
      mockApiJson("post", postPause, unavailable, {
        body: { code: "internal", status: unavailable, title: "Unavailable", type: "about:blank" },
        inspect: capture,
      }),
    );
    try {
      await pauseThenRetry(server, capture);
      await waitFor(() => expect(keys).toHaveLength(2));
      expect(keys[0]).toStrictEqual(expect.any(String));
      expect(keys[1]).toBe(keys[0]);
    } finally {
      server.close();
    }
  });
});
