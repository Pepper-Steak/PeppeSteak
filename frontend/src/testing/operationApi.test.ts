// biome-ignore-all lint/security/noSecrets: API 応答は合成データを使う。
import { setupServer } from "msw/node";
import { describe, expect, it, vi } from "vitest";
import { createPrepareInstanceStart } from "../application/compute/instancePower.ts";
import {
  createOperationPoller,
  type PollingResult,
} from "../application/operation/pollOperation.ts";
import { createApiClient } from "../infrastructure/api/client.ts";
import type { components } from "../infrastructure/api/schema.gen.ts";
import { createInstancePowerApi } from "../infrastructure/compute/instancePowerApi.ts";
import { browserPollingClock } from "../infrastructure/operation/browserOperationPorts.ts";
import { createGetOperation } from "../infrastructure/operation/operationApi.ts";
import { mockApiJson, mockApiOrigin } from "./mockApi.ts";

const accepted = 202;
const ok = 200;
const intervalMs = 5;
const timeoutMs = 1000;
const idempotencyKey = "key-1";
const operation: components["schemas"]["Operation"] = {
  borrower: { id: "user-1", kind: "user" },
  createdAt: "2026-11-30T00:00:00Z",
  // biome-ignore lint/nursery/noNull: OpenAPI では未失敗の応答の failure は null。
  failure: null,
  id: "operation-1",
  kind: "start_instance",
  lendingId: "lending-1",
  requestedBy: "user-1",
  status: "pending",
  steps: [{ name: "power_on", status: "pending" }],
  target: { id: "vm-1", type: "instance" },
  updatedAt: "2026-11-30T00:00:00Z",
};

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
          canRetry: true,
          failure: { code: "compute_host.unreachable", step: "power_on" },
          status: "failed",
        },
      });
    } finally {
      server.close();
    }
  });
});
