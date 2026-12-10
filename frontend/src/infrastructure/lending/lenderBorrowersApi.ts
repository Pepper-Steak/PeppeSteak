import type { ApiResult } from "../../application/api/ApiResult.ts";
import type {
  BorrowerInstance,
  BorrowerLending,
  LenderBorrowersPort,
  LendingAction,
} from "../../application/lending/lenderBorrowers.ts";
import type { LendingTermsPatch } from "../../application/lending/lendingTermsRules.ts";
import type { Operation } from "../../application/operation/operation.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";
import { toOperation } from "../operation/operationApi.ts";

const toLending = (wire: components["schemas"]["Lending"]): BorrowerLending => ({
  borrowerId: wire.borrower.id,
  borrowerKind: wire.borrower.kind,
  expiresAt: wire.expiresAt,
  id: wire.id,
  limits: wire.limits,
  status: wire.status,
  usage: wire.usage,
});

const sendAction = (
  client: ApiClient,
  action: LendingAction,
  key: string,
): Promise<ApiResult<Operation>> => {
  const header = { "Idempotency-Key": key };
  if (action.kind === "delete") {
    const params = { header, path: { instanceId: action.instanceId } };
    return sendApiRequest(
      () => client.request("delete", "/admin/instances/{instanceId}", { params }),
      toOperation,
    );
  }
  const params = { header, path: { lendingId: action.lendingId } };
  if (action.kind === "pause") {
    return sendApiRequest(
      () => client.request("post", "/admin/lendings/{lendingId}/pause", { params }),
      toOperation,
    );
  }
  return sendApiRequest(
    () => client.request("post", "/admin/lendings/{lendingId}/resume", { params }),
    toOperation,
  );
};

const displayNames = async (client: ApiClient): Promise<ReadonlyMap<string, string>> => {
  const [users, orgs] = await Promise.all([
    sendApiRequest(
      () => client.request("get", "/admin/users"),
      ({ items }) => items,
    ),
    sendApiRequest(
      () => client.request("get", "/admin/organizations"),
      ({ items }) => items,
    ),
  ]);
  const result = new Map<string, string>();
  if (users.kind === "success") {
    for (const user of users.data) {
      result.set(`user:${user.id}`, user.displayName);
    }
  }
  if (orgs.kind === "success") {
    for (const org of orgs.data) {
      result.set(`organization:${org.id}`, org.name);
    }
  }
  return result;
};

const readList = async (client: ApiClient): Promise<ApiResult<readonly BorrowerLending[]>> => {
  const result = await sendApiRequest(
    () => client.request("get", "/admin/lendings"),
    ({ items }) => items.map(toLending),
  );
  if (result.kind !== "success" || result.data.length === 0) {
    return result;
  }
  const names = await displayNames(client);
  return {
    data: result.data.map(({ id, borrowerId, borrowerKind, expiresAt, status, limits, usage }) => ({
      borrowerId,
      borrowerKind,
      expiresAt,
      id,
      limits,
      name: names.get(`${borrowerKind}:${borrowerId}`),
      status,
      usage,
    })),
    kind: "success",
  };
};

const configuredSizes = async (client: ApiClient): Promise<ReadonlyMap<string, number>> => {
  const result = await sendApiRequest(
    () => client.request("get", "/catalog/sizes"),
    ({ items }) => new Map(items.map(({ id, storageGiB }) => [id, storageGiB])),
  );
  if (result.kind === "success") {
    return result.data;
  }
  return new Map<string, number>();
};

const readInstances = async (
  client: ApiClient,
  lendingId: string,
): Promise<ApiResult<readonly BorrowerInstance[]>> => {
  const result = await sendApiRequest(
    () =>
      client.request("get", "/admin/lendings/{lendingId}/instances", {
        params: { path: { lendingId } },
      }),
    ({ items }) => items,
  );
  if (result.kind !== "success") {
    return result;
  }
  if (result.data.length === 0) {
    return { data: [], kind: "success" };
  }
  const sizes = await configuredSizes(client);
  return {
    data: result.data.map(({ id, name, observedState, sizeId }) => ({
      configuredDiskGiB: sizes.get(sizeId),
      id,
      name,
      power: observedState,
    })),
    kind: "success",
  };
};

const createLenderBorrowersApi = (client: ApiClient): LenderBorrowersPort => ({
  act: (action: LendingAction, key: string): Promise<ApiResult<Operation>> =>
    sendAction(client, action, key),
  get: (lendingId: string): Promise<ApiResult<BorrowerLending>> =>
    sendApiRequest(
      () =>
        client.request("get", "/admin/lendings/{lendingId}", { params: { path: { lendingId } } }),
      toLending,
    ),
  instances: (lendingId: string): Promise<ApiResult<readonly BorrowerInstance[]>> =>
    readInstances(client, lendingId),
  updateTerms: (lendingId: string, patch: LendingTermsPatch): Promise<ApiResult<BorrowerLending>> =>
    sendApiRequest(
      () =>
        client.request("patch", "/admin/lendings/{lendingId}", {
          body: patch,
          params: { path: { lendingId } },
        }),
      toLending,
    ),
  list: (): Promise<ApiResult<readonly BorrowerLending[]>> => readList(client),
});

export { createLenderBorrowersApi };
