import type { ApiResult } from "../../application/api/ApiResult.ts";
import type { LendingEndImpact, LendingEndPort } from "../../application/lending/lendingEnd.ts";
import type { Operation } from "../../application/operation/operation.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";
import { toOperation } from "../operation/operationApi.ts";

const getName = (
  client: ApiClient,
  { id, kind }: components["schemas"]["BorrowerRef"],
): Promise<ApiResult<string | undefined>> => {
  if (kind === "user") {
    return sendApiRequest(
      () => client.request("get", "/admin/users"),
      ({ items }) => items.find((user) => user.id === id)?.displayName,
    );
  }
  return sendApiRequest(
    () => client.request("get", "/admin/organizations"),
    ({ items }) => items.find((organization) => organization.id === id)?.name,
  );
};

const relatedImpact = async (
  client: ApiClient,
  lending: components["schemas"]["Lending"],
  params: { readonly path: { readonly lendingId: string } },
): Promise<ApiResult<LendingEndImpact>> => {
  const [name, instances, publications] = await Promise.all([
    getName(client, lending.borrower),
    sendApiRequest(
      () => client.request("get", "/admin/lendings/{lendingId}/instances", { params }),
      ({ items }) => items.map((instance) => instance.name),
    ),
    sendApiRequest(
      () => client.request("get", "/admin/lendings/{lendingId}/endpoints", { params }),
      ({ items }) => items.map((endpoint) => endpoint.publicName),
    ),
  ]);
  if (name.kind !== "success") {
    return name;
  }
  if (instances.kind !== "success") {
    return instances;
  }
  if (publications.kind !== "success") {
    return publications;
  }
  if (name.data === undefined || name.data.trim().length === 0) {
    return { kind: "unexpected", status: undefined };
  }
  return {
    data: {
      id: params.path.lendingId,
      instances: instances.data,
      name: name.data,
      publications: publications.data,
      status: lending.status,
    },
    kind: "success",
  };
};

const readImpact = async (
  client: ApiClient,
  lendingId: string,
): Promise<ApiResult<LendingEndImpact>> => {
  const params = { path: { lendingId } };
  const lending = await sendApiRequest(
    () => client.request("get", "/admin/lendings/{lendingId}", { params }),
    (data) => data,
  );
  if (lending.kind !== "success") {
    return lending;
  }
  return relatedImpact(client, lending.data, params);
};

const createLendingEndApi = (client: ApiClient): LendingEndPort => ({
  end: (lendingId: string, key: string): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        client.request("post", "/admin/lendings/{lendingId}/terminate", {
          params: { header: { "Idempotency-Key": key }, path: { lendingId } },
        }),
      toOperation,
    ),
  impact: (lendingId: string): Promise<ApiResult<LendingEndImpact>> =>
    readImpact(client, lendingId),
});

export { createLendingEndApi };
