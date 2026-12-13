import type { QueryKey } from "@tanstack/react-query";
import type { ApiResult } from "./client.ts";
import { browserApiClient, sendApiRequest } from "./client.ts";
import { type Operation, toOperation } from "./operation.ts";
import { ownerQueryKey, type QueryOwner } from "./queryKeys.ts";
import { type ApiQueryOptions, apiQueryOptions } from "./queryOptions.ts";
import type { components } from "./schema.gen.ts";

type PublicationEndpoint = Omit<WireEndpoint, "activeOperationId" | "observedAt"> & {
  readonly activeOperationId: string | undefined;
};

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

type PublicName = components["schemas"]["PublicName"];

interface PublicEndpointDetail extends PublicationInput {
  readonly id: string;
  readonly dns: PartState;
  readonly route: PartState;
  readonly tls: PartState;
}

type PublicationInput = components["schemas"]["CreateEndpointRequest"];

type PartState = components["schemas"]["EndpointPartState"];

type WireEndpoint = components["schemas"]["Endpoint"];

const toEndpoint = ({
  activeOperationId,
  observedAt: _observedAt,
  ...wire
}: WireEndpoint): PublicationEndpoint => ({
  ...wire,
  activeOperationId: activeOperationId ?? undefined,
});

const publication: PublicationPort = {
  listEndpoints: (borrowerId: string): ReturnType<PublicationPort["listEndpoints"]> =>
    sendApiRequest(
      () =>
        browserApiClient.request("get", "/borrowers/{borrowerId}/endpoints", {
          params: { path: { borrowerId } },
        }),
      ({ items }) => items.map(toEndpoint),
    ),
};

const publicationActionApi: PublicationActionPort = {
  create: (
    borrowerId: string,
    body: PublicationInput,
    key: string,
  ): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        browserApiClient.request("post", "/borrowers/{borrowerId}/endpoints", {
          body,
          params: { header: { "Idempotency-Key": key }, path: { borrowerId } },
        }),
      toOperation,
    ),
  get: (endpointId: string): Promise<ApiResult<PublicEndpointDetail>> =>
    sendApiRequest(
      () =>
        browserApiClient.request("get", "/endpoints/{endpointId}", {
          params: { path: { endpointId } },
        }),
      toEndpoint,
    ),
  names: (borrowerId: string): Promise<ApiResult<readonly PublicName[]>> =>
    sendApiRequest(
      () =>
        browserApiClient.request("get", "/borrowers/{borrowerId}/public-names", {
          params: { path: { borrowerId } },
        }),
      ({ items }) => items.map(({ name, status }) => ({ name, status })),
    ),
  remove: (endpointId: string, key: string): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        browserApiClient.request("delete", "/endpoints/{endpointId}", {
          params: { header: { "Idempotency-Key": key }, path: { endpointId } },
        }),
      toOperation,
    ),
};

const endpointsKey = (owner: QueryOwner): QueryKey =>
  ownerQueryKey("publication", owner, "endpoints");
const publicNamesKey = (owner: QueryOwner): QueryKey =>
  ownerQueryKey("publication", owner, "names");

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

export { endpointsOptions, publication, publicationActionApi, publicationKeys, publicNamesOptions };
