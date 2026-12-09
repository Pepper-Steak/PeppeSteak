import type { ApiResult } from "../../application/api/ApiResult.ts";
import type {
  HistoryLending,
  HistoryResourceKind,
  NamedHistoryResource,
  OperationFilters,
  OperationHistoryNames,
  OperationHistoryPort,
} from "../../application/operation/history.ts";
import type { Operation } from "../../application/operation/operation.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import { toOperation } from "./operationApi.ts";

const createHistoryNames = (client: ApiClient): OperationHistoryNames => ({
  users: (): Promise<ApiResult<readonly NamedHistoryResource[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/users"),
      ({ items }) => items.map(({ id, displayName }) => ({ id, name: displayName })),
    ),
  organizations: (): Promise<ApiResult<readonly NamedHistoryResource[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/organizations"),
      ({ items }) => items.map(({ id, name }) => ({ id, name })),
    ),
  lendings: (): Promise<ApiResult<readonly HistoryLending[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/lendings"),
      ({ items }) => items.map(({ id, borrower, expiresAt }) => ({ borrower, expiresAt, id })),
    ),
  resources: (
    lendingId: string,
    kind: HistoryResourceKind,
  ): Promise<ApiResult<readonly NamedHistoryResource[]>> => {
    const params = { path: { lendingId } };
    if (kind === "instance") {
      return sendApiRequest(
        () => client.request("get", "/admin/lendings/{lendingId}/instances", { params }),
        ({ items }) => items.map(({ id, name }) => ({ id, name })),
      );
    }
    return sendApiRequest(
      () => client.request("get", "/admin/lendings/{lendingId}/endpoints", { params }),
      ({ items }) => items.map(({ id, publicName }) => ({ id, name: publicName })),
    );
  },
});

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
  names: createHistoryNames(client),
  retry: (operationId: string, key: string): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        client.request("post", "/operations/{operationId}/retry", {
          params: { header: { "Idempotency-Key": key }, path: { operationId } },
        }),
      toOperation,
    ),
});
