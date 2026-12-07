import type { ApiResult } from "../../application/api/ApiResult.ts";
import type { Operation } from "../../application/operation/operation.ts";
import type { OperationReadPort } from "../../application/operation/operationReads.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import { toOperation } from "./operationApi.ts";

const createOperationReadsApi = (client: ApiClient): OperationReadPort => ({
  list: (borrowerId: string): ReturnType<OperationReadPort["list"]> =>
    listOperations(client, borrowerId),
  retry: (operationId: string, key: string): ReturnType<OperationReadPort["retry"]> =>
    retryOperation(client, operationId, key),
});

const listOperations = (
  client: ApiClient,
  borrowerId: string,
): Promise<ApiResult<readonly Operation[]>> =>
  sendApiRequest(
    () =>
      client.request("get", "/borrowers/{borrowerId}/operations", {
        params: { path: { borrowerId } },
      }),
    ({ items }) => items.map(toOperation),
  );

const retryOperation = (
  client: ApiClient,
  operationId: string,
  key: string,
): Promise<ApiResult<Operation>> =>
  sendApiRequest(
    () =>
      client.request("post", "/operations/{operationId}/retry", {
        params: { header: { "Idempotency-Key": key }, path: { operationId } },
      }),
    toOperation,
  );

export { createOperationReadsApi };
