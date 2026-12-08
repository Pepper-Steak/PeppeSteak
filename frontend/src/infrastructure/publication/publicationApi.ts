import type { ApiResult } from "../../application/api/ApiResult.ts";
import type { Operation } from "../../application/operation/operation.ts";
import type {
  PublicationActionPort,
  PublicationInput,
  PublicEndpointDetail,
  PublicName,
} from "../../application/publication/publications.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";
import { toOperation } from "../operation/operationApi.ts";

const toEndpoint = ({
  id,
  dns,
  route,
  tls,
  publicName,
  instanceId,
  port,
}: components["schemas"]["Endpoint"]): PublicEndpointDetail => ({
  dns,
  id,
  instanceId,
  port,
  publicName,
  route,
  tls,
});

export const createPublicationActionApi = (api: ApiClient): PublicationActionPort => ({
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
