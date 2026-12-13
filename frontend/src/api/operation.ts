import type { QueryKey } from "@tanstack/react-query";
import type { WaitSignal } from "../lib/wait.ts";
import type { ApiResult } from "./client.ts";
import { type ApiClient, browserApiClient, sendApiRequest } from "./client.ts";
import { ownerQueryKey, type QueryOwner } from "./queryKeys.ts";
import { type ApiQueryOptions, apiQueryOptions } from "./queryOptions.ts";
import type { components } from "./schema.gen.ts";

interface Operation {
  readonly id: string;
  readonly kind: string;
  readonly target: { readonly type: "lending" | "instance" | "endpoint"; readonly id: string };
  readonly borrower: { readonly kind: "user" | "organization"; readonly id: string };
  readonly lendingId: string;
  readonly requestedBy: string | undefined;
  readonly status: OperationStatus;
  readonly steps: readonly {
    readonly name: string;
    readonly status: "pending" | "running" | "succeeded" | "failed";
  }[];
  readonly failure: { readonly step: string; readonly code: string } | undefined;
  readonly createdAt: string;
  readonly updatedAt: string;
}

type OperationStatus =
  | "pending"
  | "running"
  | "succeeded"
  | "failed"
  | "waiting_for_input"
  | "canceled";

interface ActionNotice {
  readonly id: string;
  readonly reason: ActionReason;
  readonly summary: string;
  readonly details?: string | undefined;
  readonly target: string;
  readonly detectedAt: string;
}

type ActionReason = components["schemas"]["ActionRequiredItem"]["reason"];

type GetOperation = (
  id: string,
  timeoutMs: number,
  signal?: PollingSignal,
) => Promise<ApiResult<Operation>>;

type PollingSignal = WaitSignal;

interface HistoryLending {
  readonly id: string;
  readonly borrower: Operation["borrower"];
  readonly expiresAt: string;
}

type HistoryResourceKind = Exclude<Operation["target"]["type"], "lending">;

interface NamedHistoryResource {
  readonly id: string;
  readonly name: string;
}

interface OperationFilters {
  readonly lendingId?: string;
  readonly kind?: OperationKind;
  readonly status?: OperationStatus;
}

type OperationKind =
  | "create_instance"
  | "start_instance"
  | "stop_instance"
  | "delete_instance"
  | "create_endpoint"
  | "delete_endpoint"
  | "pause_lending"
  | "resume_lending"
  | "terminate_lending";

interface OperationHistoryPort {
  readonly list: (filters: OperationFilters) => Promise<ApiResult<readonly Operation[]>>;
  readonly get: (operationId: string) => Promise<ApiResult<Operation>>;
  readonly retry: (operationId: string, key: string) => Promise<ApiResult<Operation>>;
}

interface OperationReadPort {
  readonly list: (borrowerId: string) => Promise<ApiResult<readonly Operation[]>>;
  readonly retry: (operationId: string, key: string) => Promise<ApiResult<Operation>>;
}

const toOperation = (wire: components["schemas"]["Operation"]): Operation => ({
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

const createGetOperation =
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
      return await getOperation(client, operationId, requestSignal);
    } finally {
      signal?.removeEventListener("abort", abort);
    }
  };

const createOperationHistoryApi = (client: ApiClient): OperationHistoryPort => ({
  get: (operationId: string): Promise<ApiResult<Operation>> => getOperation(client, operationId),
  list: (filters: OperationFilters): Promise<ApiResult<readonly Operation[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/operations", { params: { query: filters } }),
      ({ items }) => items.map(toOperation),
    ),
  retry: (operationId: string, key: string): Promise<ApiResult<Operation>> =>
    retryOperation(client, operationId, key),
});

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

const getOperation = (
  client: ApiClient,
  operationId: string,
  signal?: AbortSignal,
): Promise<ApiResult<Operation>> => {
  const options = { params: { path: { operationId } } };
  const requestOptions = Object.assign(options, signal && { signal });
  return sendApiRequest(
    () => client.request("get", "/operations/{operationId}", requestOptions),
    toOperation,
  );
};

const operationsKey = (owner: QueryOwner): QueryKey =>
  ownerQueryKey("operation", owner, "operations");
const adminOperationsKey = (owner: QueryOwner): QueryKey =>
  ownerQueryKey("operation", owner, "admin-operations");
const adminOperationKey = (owner: QueryOwner, operationId: string): QueryKey => [
  ...ownerQueryKey("operation", owner, "admin-operation"),
  operationId,
];

const operationsOptions = (owner: QueryOwner): ApiQueryOptions<readonly Operation[]> =>
  apiQueryOptions(operationsKey(owner), () => listOperations(browserApiClient, owner.id));

const adminOperationsOptions = (
  owner: QueryOwner,
  filters: OperationFilters,
): ApiQueryOptions<readonly Operation[]> =>
  apiQueryOptions([...adminOperationsKey(owner), filters], () =>
    createOperationHistoryApi(browserApiClient).list(filters),
  );

const adminOperationOptions = (owner: QueryOwner, id: string): ApiQueryOptions<Operation> =>
  apiQueryOptions(adminOperationKey(owner, id), () => getOperation(browserApiClient, id));

const operationKeys = {
  borrower: operationsKey,
  adminList: adminOperationsKey,
  adminDetail: adminOperationKey,
} as const;

export type {
  ActionNotice,
  ActionReason,
  GetOperation,
  HistoryLending,
  HistoryResourceKind,
  NamedHistoryResource,
  Operation,
  OperationFilters,
  OperationHistoryPort,
  OperationKind,
  OperationReadPort,
  OperationStatus,
  PollingSignal,
};

export {
  adminOperationOptions,
  adminOperationsOptions,
  createGetOperation,
  createOperationHistoryApi,
  createOperationReadsApi,
  operationKeys,
  operationsOptions,
  toOperation,
};
