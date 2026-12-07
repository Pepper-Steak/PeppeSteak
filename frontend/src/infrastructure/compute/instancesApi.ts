import type { ApiResult } from "../../application/api/ApiResult.ts";
import type {
  ComputePort,
  CreateInstanceInput,
  InstanceConnection,
  InstanceEndpoint,
  InstanceSize,
  InstanceTemplate,
} from "../../application/compute/instances.ts";
import type { Operation } from "../../application/operation/operation.ts";
import type { ComputeInstance } from "../../domain/compute/instance.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";
import { toOperation } from "../operation/operationApi.ts";

type WireInstance = components["schemas"]["Instance"];
type WireEndpoint = components["schemas"]["Endpoint"];
type WireConnection = components["schemas"]["Connection"];

const toInstance = (wire: WireInstance): ComputeInstance => ({
  activeOperationId: wire.activeOperationId ?? undefined,
  borrowerId: wire.borrower.id,
  createdAt: wire.createdAt,
  desiredState: wire.desiredState,
  id: wire.id,
  ipAddress: wire.ipAddress,
  keyLookupEnabled: wire.keyLookupEnabled,
  lendingId: wire.lendingId,
  lifecycle: wire.lifecycle,
  name: wire.name,
  observedAt: wire.observedAt,
  observedState: wire.observedState,
  sizeId: wire.sizeId,
  templateId: wire.templateId,
});

const toConnection = (wire: WireConnection): InstanceConnection => ({
  bastionHost: wire.bastionHost,
  bastionHostKeyFingerprint: wire.bastionHostKeyFingerprint,
  bastionPort: wire.bastionPort,
  bastionUser: wire.bastionUser,
  instanceAddress: wire.instanceAddress,
  instanceHostKeyFingerprint: wire.instanceHostKeyFingerprint,
  instanceUser: wire.instanceUser,
  status: wire.status,
});

const createInstancesApi = (client: ApiClient): ComputePort => ({
  createInstance: (
    borrowerId: string,
    input: CreateInstanceInput,
    key: string,
  ): ReturnType<ComputePort["createInstance"]> => createInstance(client, borrowerId, input, key),
  deleteInstance: (instanceId: string, key: string): ReturnType<ComputePort["deleteInstance"]> =>
    deleteInstance(client, instanceId, key),
  getConnection: (instanceId: string): ReturnType<ComputePort["getConnection"]> =>
    getConnection(client, instanceId),
  getInstance: (instanceId: string): ReturnType<ComputePort["getInstance"]> =>
    getInstance(client, instanceId),
  listEndpoints: (borrowerId: string): ReturnType<ComputePort["listEndpoints"]> =>
    listEndpoints(client, borrowerId),
  listInstances: (borrowerId: string): ReturnType<ComputePort["listInstances"]> =>
    listInstances(client, borrowerId),
  listSizes: (): ReturnType<ComputePort["listSizes"]> => listSizes(client),
  listTemplates: (): ReturnType<ComputePort["listTemplates"]> => listTemplates(client),
  startInstance: (instanceId: string, key: string): ReturnType<ComputePort["startInstance"]> =>
    startInstance(client, instanceId, key),
  stopInstance: (instanceId: string, key: string): ReturnType<ComputePort["stopInstance"]> =>
    stopInstance(client, instanceId, key),
  updateKeyLookup: (
    instanceId: string,
    isKeyLookupEnabled: boolean,
  ): ReturnType<ComputePort["updateKeyLookup"]> =>
    updateKeyLookup(client, instanceId, isKeyLookupEnabled),
});

const createInstance = (
  client: ApiClient,
  borrowerId: string,
  input: CreateInstanceInput,
  key: string,
): Promise<ApiResult<Operation>> =>
  sendApiRequest(
    () =>
      client.request("post", "/borrowers/{borrowerId}/instances", {
        body: input,
        params: { header: { "Idempotency-Key": key }, path: { borrowerId } },
      }),
    toOperation,
  );

const deleteInstance = (
  client: ApiClient,
  instanceId: string,
  key: string,
): Promise<ApiResult<Operation>> =>
  sendApiRequest(
    () =>
      client.request("delete", "/instances/{instanceId}", {
        params: { header: { "Idempotency-Key": key }, path: { instanceId } },
      }),
    toOperation,
  );

const getConnection = (
  client: ApiClient,
  instanceId: string,
): Promise<ApiResult<InstanceConnection>> =>
  sendApiRequest(
    () =>
      client.request("get", "/instances/{instanceId}/connection", {
        params: { path: { instanceId } },
      }),
    toConnection,
  );

const getInstance = (client: ApiClient, instanceId: string): Promise<ApiResult<ComputeInstance>> =>
  sendApiRequest(
    () => client.request("get", "/instances/{instanceId}", { params: { path: { instanceId } } }),
    toInstance,
  );

const listEndpoints = (
  client: ApiClient,
  borrowerId: string,
): Promise<ApiResult<readonly InstanceEndpoint[]>> =>
  sendApiRequest(
    () =>
      client.request("get", "/borrowers/{borrowerId}/endpoints", {
        params: { path: { borrowerId } },
      }),
    ({ items }) =>
      items.map(
        (item: WireEndpoint): InstanceEndpoint => ({
          ...item,
          activeOperationId: item.activeOperationId ?? undefined,
        }),
      ),
  );

const listInstances = (
  client: ApiClient,
  borrowerId: string,
): Promise<ApiResult<readonly ComputeInstance[]>> =>
  sendApiRequest(
    () =>
      client.request("get", "/borrowers/{borrowerId}/instances", {
        params: { path: { borrowerId } },
      }),
    ({ items }) => items.map(toInstance),
  );

const listSizes = (client: ApiClient): Promise<ApiResult<readonly InstanceSize[]>> =>
  sendApiRequest(
    () => client.request("get", "/catalog/sizes"),
    ({ items }) => items,
  );

const listTemplates = (client: ApiClient): Promise<ApiResult<readonly InstanceTemplate[]>> =>
  sendApiRequest(
    () => client.request("get", "/catalog/templates"),
    ({ items }) => items,
  );

const startInstance = (
  client: ApiClient,
  instanceId: string,
  key: string,
): Promise<ApiResult<Operation>> =>
  sendApiRequest(
    () =>
      client.request("post", "/instances/{instanceId}/start", {
        params: { header: { "Idempotency-Key": key }, path: { instanceId } },
      }),
    toOperation,
  );

const stopInstance = (
  client: ApiClient,
  instanceId: string,
  key: string,
): Promise<ApiResult<Operation>> =>
  sendApiRequest(
    () =>
      client.request("post", "/instances/{instanceId}/stop", {
        params: { header: { "Idempotency-Key": key }, path: { instanceId } },
      }),
    toOperation,
  );

const updateKeyLookup = (
  client: ApiClient,
  instanceId: string,
  isKeyLookupEnabled: boolean,
): Promise<ApiResult<ComputeInstance>> =>
  sendApiRequest(
    () =>
      client.request("patch", "/instances/{instanceId}", {
        body: { keyLookupEnabled: isKeyLookupEnabled },
        params: { path: { instanceId } },
      }),
    toInstance,
  );

export { createInstancesApi };
