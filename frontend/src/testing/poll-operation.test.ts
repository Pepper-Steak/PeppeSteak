// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と固定のテストデータを使う。
import { describe, expect, it, vi } from "vitest";
import type { ApiResult } from "../api/client.ts";
import { createPrepareInstanceStart } from "../features/compute/instancePower.ts";
import type { PollingClock } from "../features/operation/browserOperationPorts.ts";
import {
  type Operation,
  type OperationStatus,
  prepareOperationSubmission,
} from "../features/operation/operation.ts";
import {
  createOperationPoller,
  type GetOperation,
  type PollingOptions,
} from "../features/operation/pollOperation.ts";

const snapshot = (status: OperationStatus): Operation => ({
  borrower: { id: "viewer-1", kind: "user" },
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

describe("新しい依頼の送信", () => {
  it("別の VM に別のキーを使う", async () => {
    const generate = vi
      .fn<() => string>()
      .mockReturnValueOnce("key-1")
      .mockReturnValueOnce("key-2");
    const start = vi.fn(
      (_id: string, _key: string): Promise<ApiResult<Operation>> =>
        Promise.resolve({ data: snapshot("pending"), kind: "success" }),
    );
    const prepare = createPrepareInstanceStart({ start }, generate);
    await prepare("vm-1")();
    await prepare("vm-2")();
    expect(start).toHaveBeenNthCalledWith(1, "vm-1", "key-1");
    expect(start).toHaveBeenNthCalledWith(2, "vm-2", "key-2");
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
        undefined,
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
      undefined,
    );
  });

  it.each([
    { expected: "finished", status: "succeeded" },
    { expected: "timedOut", status: "running" },
  ] as const)("期限に達しても取得した $status を使う", async ({ expected, status }) => {
    const clock = makeClock();
    const operation = snapshot(status);
    const read = async (_id: string, remaining: number): Promise<ApiResult<Operation>> => {
      await clock.wait(remaining);
      return { data: operation, kind: "success" };
    };
    await expect(
      createOperationPoller(read, clock)(snapshot("pending"), options),
    ).resolves.toStrictEqual({ kind: expected, operation });
  });
});

const intervalMs = 10;
const timeoutMs = 100;
const retryOptions: PollingOptions = { intervalMs, timeoutMs };
const notImplemented = 501;
const unavailable = 503;

describe("照会の再試行の上限", () => {
  it("通信エラーに対し2回再試行して停止", async () => {
    const operation = snapshot("pending");
    const read = vi.fn<GetOperation>().mockResolvedValue({ kind: "network" });
    await expect(
      createOperationPoller(read, makeClock())(operation, retryOptions),
    ).resolves.toStrictEqual({
      error: { kind: "network" },
      kind: "unavailable",
      operation,
    });
    const remaining = timeoutMs - intervalMs;
    expect(read.mock.calls).toStrictEqual([
      [operation.id, remaining, undefined],
      [operation.id, remaining - intervalMs, undefined],
      [operation.id, remaining - intervalMs * 2, undefined],
    ]);
  });
});

describe("照会を続ける条件", () => {
  it("取得に成功すると次の失敗を再試行できる", async () => {
    const finished = snapshot("succeeded");
    const temporary = { kind: "unexpected", status: unavailable } as const;
    const read = vi
      .fn<GetOperation>()
      .mockResolvedValueOnce(temporary)
      .mockResolvedValueOnce(temporary)
      .mockResolvedValueOnce({ data: snapshot("running"), kind: "success" })
      .mockResolvedValueOnce(temporary)
      .mockResolvedValue({ data: finished, kind: "success" });
    await expect(
      createOperationPoller(read, makeClock())(snapshot("pending"), retryOptions),
    ).resolves.toStrictEqual({ kind: "finished", operation: finished });
  });

  it("501 は再試行せずに返す", async () => {
    const operation = snapshot("pending");
    const error = { kind: "unexpected", status: notImplemented } as const;
    const read = vi.fn<GetOperation>().mockResolvedValue(error);
    await expect(
      createOperationPoller(read, makeClock())(operation, retryOptions),
    ).resolves.toStrictEqual({
      error,
      kind: "unavailable",
      operation,
    });
    expect(read).toHaveBeenCalledExactlyOnceWith(operation.id, timeoutMs - intervalMs, undefined);
  });
});
