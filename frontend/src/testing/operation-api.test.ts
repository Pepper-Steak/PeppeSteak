// biome-ignore-all lint/security/noSecrets: API 応答は合成データを使う。

import { setupServer } from "msw/node";
import createClient from "openapi-fetch";
import { describe, expect, it, vi } from "vitest";
import { createPrepareInstanceStart } from "../application/compute/instancePower.ts";
import {
  createOperationPoller,
  type PollingResult,
} from "../application/operation/pollOperation.ts";
import { apiBasePath, createApiClient } from "../infrastructure/api/client.ts";
import type { paths } from "../infrastructure/api/schema.gen.ts";
import { createInstancePowerApi } from "../infrastructure/compute/instancePowerApi.ts";
import { browserPollingClock } from "../infrastructure/operation/browserOperationPorts.ts";
import { createGetOperation, toOperation } from "../infrastructure/operation/operationApi.ts";
import { mockApiJson, mockApiOrigin } from "./mockApi.ts";
import { pendingOperation as operation } from "./operationFixture.ts";

const accepted = 202;
const ok = 200;
const intervalMs = 5;
const timeoutMs = 1000;
const idempotencyKey = "key-1";

const startAndPoll = async (): Promise<PollingResult> => {
  const api = createApiClient(mockApiOrigin);
  const prepare = createPrepareInstanceStart(createInstancePowerApi(api), () => idempotencyKey);
  const response = await prepare(operation.target.id)();
  if (response.kind !== "success") {
    throw new Error("受付失敗");
  }
  const poll = createOperationPoller(createGetOperation(api), browserPollingClock);
  return poll(response.data, { intervalMs, timeoutMs });
};

describe("操作 API", () => {
  it("受付後に失敗した段階を取得", async () => {
    const inspect = vi.fn((request: Request): void => {
      expect(request.headers.get("Idempotency-Key")).toBe(idempotencyKey);
    });
    const server = setupServer(
      mockApiJson("post", "/instances/{instanceId}/start", accepted, { body: operation, inspect }),
      mockApiJson("get", "/operations/{operationId}", ok, {
        body: {
          ...operation,
          failure: { code: "compute_host.unreachable", step: "power_on" },
          status: "failed",
          steps: [{ name: "power_on", status: "failed" }],
        },
      }),
    );
    server.listen({ onUnhandledFrame: "error" });
    try {
      await expect(startAndPoll()).resolves.toMatchObject({
        kind: "finished",
        operation: {
          failure: { code: "compute_host.unreachable", step: "power_on" },
          status: "failed",
        },
      });
    } finally {
      server.close();
    }
  });
});

describe("通信中の操作照会", () => {
  it("中止を HTTP リクエストへ伝える", async () => {
    const started = Promise.withResolvers<AbortSignal>();
    const api = createClient<paths>({
      baseUrl: mockApiOrigin + apiBasePath,
      fetch: (request: Request): Promise<Response> =>
        new Promise<Response>((_resolve, reject) => {
          const { signal } = request;
          signal.addEventListener("abort", () => reject(signal.reason), { once: true });
          started.resolve(signal);
        }),
    });
    const controller = new AbortController();
    const poll = createOperationPoller(createGetOperation(api), browserPollingClock);
    const initial = toOperation(operation);
    const result = poll(initial, { intervalMs, signal: controller.signal, timeoutMs });
    const requestSignal = await started.promise;
    controller.abort();
    expect(requestSignal.aborted).toBe(true);
    await expect(result).resolves.toStrictEqual({ kind: "aborted", operation: initial });
  });
});
