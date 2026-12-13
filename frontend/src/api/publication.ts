import type { QueryKey } from "@tanstack/react-query";
import type { ApiResult } from "./client.ts";
import { type ApiClient, browserApiClient, sendApiRequest } from "./client.ts";
import { type Operation, toOperation } from "./operation.ts";
import { ownerQueryKey, type QueryOwner } from "./queryKeys.ts";
import { type ApiQueryOptions, apiQueryOptions } from "./queryOptions.ts";
import type { components } from "./schema.gen.ts";

interface PublicationEndpoint {
  readonly id: string;
  readonly publicName: string;
  readonly instanceId: string;
  readonly port: number;
  readonly dns: "pending" | "ready" | "failed";
  readonly route: "pending" | "ready" | "failed";
  readonly tls: "pending" | "ready" | "failed";
  readonly activeOperationId: string | undefined;
}

interface PublicationPort {
  readonly listEndpoints: (
    borrowerId: string,
  ) => Promise<ApiResult<readonly PublicationEndpoint[]>>;
}

interface PublicationActionPort extends PublicationDetails {
  readonly create: (
    borrower: string,
    input: PublicationInput,
    key: string,
  ) => Promise<ApiResult<Operation>>;
  readonly remove: (id: string, key: string) => Promise<ApiResult<Operation>>;
}

interface PublicationDetails {
  readonly names: (borrower: string) => Promise<ApiResult<readonly PublicName[]>>;
  readonly get: (id: string) => Promise<ApiResult<PublicEndpointDetail>>;
}

interface PublicName {
  readonly name: string;
  readonly status: "held" | "in_use";
}

interface PublicEndpointDetail extends PublicationInput {
  readonly id: string;
  readonly dns: PartState;
  readonly route: PartState;
  readonly tls: PartState;
}

interface PublicationInput {
  readonly publicName: string;
  readonly instanceId: string;
  readonly port: number;
}

type PartState = "pending" | "ready" | "failed";

type WireEndpoint = components["schemas"]["Endpoint"];

const toEndpoint = (wire: WireEndpoint): PublicationEndpoint => ({
  activeOperationId: wire.activeOperationId ?? undefined,
  dns: wire.dns,
  id: wire.id,
  instanceId: wire.instanceId,
  port: wire.port,
  publicName: wire.publicName,
  route: wire.route,
  tls: wire.tls,
});

const createPublicationApi = (client: ApiClient): PublicationPort => ({
  listEndpoints: (borrowerId: string): ReturnType<PublicationPort["listEndpoints"]> =>
    sendApiRequest(
      () =>
        client.request("get", "/borrowers/{borrowerId}/endpoints", {
          params: { path: { borrowerId } },
        }),
      ({ items }) => items.map(toEndpoint),
    ),
});

const publication = createPublicationApi(browserApiClient);

const createPublicationActionApi = (api: ApiClient): PublicationActionPort => ({
  create: (
    borrowerId: string,
    body: PublicationInput,
    key: string,
  ): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        api.request("post", "/borrowers/{borrowerId}/endpoints", {
          body,
          params: { header: { "Idempotency-Key": key }, path: { borrowerId } },
        }),
      toOperation,
    ),
  get: (endpointId: string): Promise<ApiResult<PublicEndpointDetail>> =>
    sendApiRequest(
      () => api.request("get", "/endpoints/{endpointId}", { params: { path: { endpointId } } }),
      toEndpoint,
    ),
  names: (borrowerId: string): Promise<ApiResult<readonly PublicName[]>> =>
    sendApiRequest(
      () =>
        api.request("get", "/borrowers/{borrowerId}/public-names", {
          params: { path: { borrowerId } },
        }),
      ({ items }) => items.map(({ name, status }) => ({ name, status })),
    ),
  remove: (endpointId: string, key: string): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        api.request("delete", "/endpoints/{endpointId}", {
          params: { header: { "Idempotency-Key": key }, path: { endpointId } },
        }),
      toOperation,
    ),
});

const endpointsKey = (owner: QueryOwner): QueryKey =>
  ownerQueryKey("publication", owner, "endpoints");
const publicNamesKey = (owner: QueryOwner): QueryKey =>
  ownerQueryKey("publication", owner, "names");
const publicationActionApi = createPublicationActionApi(browserApiClient);

const endpointsOptions = (owner: QueryOwner): ApiQueryOptions<readonly PublicationEndpoint[]> =>
  apiQueryOptions(endpointsKey(owner), () => publication.listEndpoints(owner.id));

const publicNamesOptions = (owner: QueryOwner): ApiQueryOptions<readonly PublicName[]> =>
  apiQueryOptions(publicNamesKey(owner), () => publicationActionApi.names(owner.id));

const publicationKeys = {
  endpoints: endpointsKey,
  names: publicNamesKey,
} as const;

export type {
  PartState,
  PublicationActionPort,
  PublicationDetails,
  PublicationEndpoint,
  PublicationInput,
  PublicationPort,
  PublicEndpointDetail,
  PublicName,
};

export {
  createPublicationActionApi,
  createPublicationApi,
  endpointsOptions,
  publication,
  publicationKeys,
  publicNamesOptions,
};
