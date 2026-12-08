import type { ApiResult } from "../../application/api/ApiResult.ts";
import type {
  OperationFilters,
  OperationHistoryPort,
} from "../../application/operation/history.ts";
import type { Operation } from "../../application/operation/operation.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import { toOperation } from "./operationApi.ts";

export const createOperationHistoryApi = (client: ApiClient): OperationHistoryPort => ({
  get: (operationId: string): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        client.request("get", "/operations/{operationId}", { params: { path: { operationId } } }),
      toOperation,
    ),
  list: (filters: OperationFilters): Promise<ApiResult<readonly Operation[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/operations", { params: { query: filters } }),
      ({ items }) => items.map(toOperation),
    ),
  retry: (operationId: string, key: string): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        client.request("post", "/operations/{operationId}/retry", {
          params: { header: { "Idempotency-Key": key }, path: { operationId } },
        }),
      toOperation,
    ),
});
