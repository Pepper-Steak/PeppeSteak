import type { ApiResult } from "../../application/api/ApiResult.ts";
import type { Operation } from "../../application/operation/operation.ts";
import type { GetOperation } from "../../application/operation/pollOperation.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";

export const toOperation = (wire: components["schemas"]["Operation"]): Operation => ({
  borrower: { id: wire.borrower.id, kind: wire.borrower.kind },
  canRetry: wire.status === "failed" || wire.status === "waiting_for_input",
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
  (operationId: string, timeoutMs: number): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        client.request("get", "/operations/{operationId}", {
          params: { path: { operationId } },
          signal: AbortSignal.timeout(Math.ceil(timeoutMs)),
        }),
      toOperation,
    );
