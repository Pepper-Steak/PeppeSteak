import type { ApiResult } from "../../application/api/ApiResult.ts";
import type { Operation } from "../../application/operation/operation.ts";
import type { GetOperation, PollingSignal } from "../../application/operation/pollOperation.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";

export const toOperation = (wire: components["schemas"]["Operation"]): Operation => ({
  borrower: { id: wire.borrower.id, kind: wire.borrower.kind },
  createdAt: wire.createdAt,
  failure: wire.failure ?? undefined,
  id: wire.id,
  kind: wire.kind,
  lendingId: wire.lendingId,
  requestedBy: wire.requestedBy ?? undefined,
  status: wire.status,
  steps: wire.steps.map(({ name, status }) => ({ name, status })),
  target: { id: wire.target.id, type: wire.target.type },
  updatedAt: wire.updatedAt,
});

export const createGetOperation =
  (client: ApiClient): GetOperation =>
  async (
    operationId: string,
    timeoutMs: number,
    signal?: PollingSignal,
  ): Promise<ApiResult<Operation>> => {
    const controller = new AbortController();
    const abort = (): void => controller.abort();
    if (signal?.aborted === true) {
      return { kind: "network" };
    }
    signal?.addEventListener("abort", abort);
    try {
      const requestSignal = AbortSignal.any([
        controller.signal,
        AbortSignal.timeout(Math.ceil(timeoutMs)),
      ]);
      return await sendApiRequest(
        () =>
          client.request("get", "/operations/{operationId}", {
            params: { path: { operationId } },
            signal: requestSignal,
          }),
        toOperation,
      );
    } finally {
      signal?.removeEventListener("abort", abort);
    }
  };
