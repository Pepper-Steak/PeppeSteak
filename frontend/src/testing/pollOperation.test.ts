// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と固定のテストデータを使う。
import { describe, expect, it, vi } from "vitest";
import type { ApiResult } from "../application/api/ApiResult.ts";
import {
  type Operation,
  type OperationStatus,
  prepareOperationSubmission,
} from "../application/operation/operation.ts";
import {
  createOperationPoller,
  type PollingClock,
} from "../application/operation/pollOperation.ts";

const snapshot = (status: OperationStatus): Operation => ({
  borrower: { id: "viewer-1", kind: "user" },
  canRetry: status === "failed" || status === "waiting_for_input",
  createdAt: "2026-11-30T00:00:00Z",
  failure: undefined,
  id: "operation-1",
  kind: "start_instance",
  lendingId: "lending-1",
  requestedBy: "viewer-1",
  status,
  steps: [],
  target: { id: "vm-1", type: "instance" },
  updatedAt: "2026-11-30T00:00:00Z",
});

const makeClock = (): PollingClock => {
  let now = 0;
  return {
    now: () => now,
    wait: (milliseconds: number): Promise<void> => {
      now += milliseconds;
      return Promise.resolve();
    },
  };
};

describe("操作の再送", () => {
  it("キーを再利用", async () => {
    const generate = vi.fn(() => "key-1");
    const send = vi.fn(
      (_key: string): Promise<ApiResult<Operation>> =>
        Promise.resolve({ data: snapshot("pending"), kind: "success" }),
    );
    const submit = prepareOperationSubmission(generate, send);
    await submit();
    await submit();
    expect(generate).toHaveBeenCalledExactlyOnceWith();
    expect(send).toHaveBeenNthCalledWith(1, "key-1");
    expect(send).toHaveBeenNthCalledWith(2, "key-1");
  });
});

describe("状態の照会", () => {
  const options = { intervalMs: 10, timeoutMs: 20 };

  it.each(["succeeded", "failed", "waiting_for_input", "canceled"] as const)(
    "状態が %s で停止",
    async (status) => {
      const operation = snapshot(status);
      const read = vi.fn(
        (): Promise<ApiResult<Operation>> => Promise.resolve({ data: operation, kind: "success" }),
      );
      await expect(
        createOperationPoller(read, makeClock())(snapshot("pending"), options),
      ).resolves.toStrictEqual({
        kind: "finished",
        operation,
      });
      expect(read).toHaveBeenCalledExactlyOnceWith(
        operation.id,
        options.timeoutMs - options.intervalMs,
      );
    },
  );

  it("期限で停止", async () => {
    const operation = snapshot("running");
    const read = vi.fn(
      (): Promise<ApiResult<Operation>> => Promise.resolve({ data: operation, kind: "success" }),
    );
    await expect(
      createOperationPoller(read, makeClock())(snapshot("pending"), options),
    ).resolves.toStrictEqual({
      kind: "timedOut",
      operation,
    });
    expect(read).toHaveBeenCalledExactlyOnceWith(
      operation.id,
      options.timeoutMs - options.intervalMs,
    );
  });

  it("通信エラーで停止", async () => {
    const operation = snapshot("pending");
    const read = (): Promise<ApiResult<Operation>> => Promise.resolve({ kind: "network" });
    await expect(
      createOperationPoller(read, makeClock())(operation, options),
    ).resolves.toStrictEqual({
      error: { kind: "network" },
      kind: "unavailable",
      operation,
    });
  });
});
