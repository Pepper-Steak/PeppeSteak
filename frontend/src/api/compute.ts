// biome-ignore-all lint/style/noExcessiveLinesPerFile: ADR に従い、このコンテキストの通信とキャッシュ定義を一箇所に置く。
import type { QueryKey } from "@tanstack/react-query";
import type { ApiResponse, ApiResult } from "./client.ts";
import { type ApiClient, browserApiClient, sendApiRequest } from "./client.ts";
import { type Operation, toOperation } from "./operation.ts";
import { ownerQueryKey, type QueryOwner } from "./queryKeys.ts";
import { type ApiQueryOptions, apiQueryOptions } from "./queryOptions.ts";
import type { components, paths } from "./schema.gen.ts";

interface AdminTemplate {
  readonly id: string;
  readonly name: string;
  readonly enabled: boolean;
  readonly sources: readonly TemplateSource[];
}

interface TemplateSource {
  readonly computeHostId: string;
  readonly vmid: number;
}

interface ComputeHost {
  readonly id: string;
  readonly name: string;
  readonly status: "online" | "maintenance" | "unreachable";
  readonly capacity: HostResources;
  readonly allocated: HostResources;
  readonly storageUsagePercent?: number | null | undefined;
  readonly datacenterFirewallEnabled?: boolean | null | undefined;
  readonly observedAt: string | null;
}

interface HostResources {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
}

interface HostAdmin {
  readonly listHosts: () => Promise<ApiResult<readonly ComputeHost[]>>;
  readonly updateHost: (
    id: string,
    change: { readonly capacity: HostResources } | { readonly maintenance: boolean },
  ) => Promise<ApiResult<ComputeHost>>;
  readonly listTemplates: () => Promise<ApiResult<readonly AdminTemplate[]>>;
  readonly registerTemplate: (
    name: string,
    sources: readonly TemplateSource[],
  ) => Promise<ApiResult<AdminTemplate>>;
  readonly updateTemplate: (id: string, enabled: boolean) => Promise<ApiResult<AdminTemplate>>;
}

interface InstancePowerPort {
  readonly start: (instanceId: string, key: string) => Promise<ApiResult<Operation>>;
}

interface ComputeInstance {
  readonly id: string;
  readonly name: string;
  readonly borrowerId: string;
  readonly lendingId: string;
  readonly templateId: string;
  readonly sizeId: string;
  readonly ipAddress: string | undefined;
  readonly lifecycle: "creating" | "awaiting_first_boot" | "ready" | "deleting";
  readonly keyLookupEnabled: boolean;
  readonly desiredState: "running" | "stopped";
  readonly observedState: "running" | "stopped" | "unknown";
  readonly observedAt: string | null;
  readonly activeOperationId: string | undefined;
  readonly createdAt: string;
}

interface ComputePort {
  readonly listTemplates: () => Promise<ApiResult<readonly InstanceTemplate[]>>;
  readonly listSizes: () => Promise<ApiResult<readonly InstanceSize[]>>;
  readonly listInstances: (borrowerId: string) => Promise<ApiResult<readonly ComputeInstance[]>>;
  readonly getInstance: (instanceId: string) => Promise<ApiResult<ComputeInstance>>;
  readonly getConnection: (instanceId: string) => Promise<ApiResult<InstanceConnection>>;
  readonly createInstance: (
    borrowerId: string,
    input: CreateInstanceInput,
    key: string,
  ) => Promise<ApiResult<Operation>>;
  readonly startInstance: (instanceId: string, key: string) => Promise<ApiResult<Operation>>;
  readonly stopInstance: (instanceId: string, key: string) => Promise<ApiResult<Operation>>;
  readonly deleteInstance: (instanceId: string, key: string) => Promise<ApiResult<Operation>>;
  readonly updateKeyLookup: (
    instanceId: string,
    enabled: boolean,
  ) => Promise<ApiResult<ComputeInstance>>;
}

interface InstanceTemplate {
  readonly id: string;
  readonly name: string;
}

interface InstanceSize {
  readonly id: string;
  readonly name: string;
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
}

interface InstanceConnection {
  readonly bastionHost: string;
  readonly bastionPort: number;
  readonly bastionUser: string;
  readonly bastionHostKeyFingerprint: string;
  readonly instanceAddress: string;
  readonly instanceUser: string;
  readonly instanceHostKeyFingerprint: string | null;
  readonly status: "preparing" | "ready" | "host_key_unknown";
}

interface CreateInstanceInput {
  readonly name: string;
  readonly templateId: string;
  readonly sizeId: string;
  readonly keyLookupEnabled: boolean;
}

const createHostAdmin = (client: ApiClient): HostAdmin => ({
  listHosts: (): Promise<ApiResult<readonly ComputeHost[]>> =>
    sendApiRequest(
      () => requestHosts(client),
      ({ items }) => items,
    ),
  listTemplates: (): Promise<ApiResult<readonly AdminTemplate[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/templates"),
      ({ items }) => items,
    ),
  registerTemplate: (
    name: string,
    sources: readonly TemplateSource[],
  ): Promise<ApiResult<AdminTemplate>> =>
    sendApiRequest(
      () => client.request("post", "/admin/templates", { body: { name, sources: [...sources] } }),
      (value) => value,
    ),
  updateHost: (
    computeHostId: string,
    body: { readonly capacity: HostResources } | { readonly maintenance: boolean },
  ): Promise<ApiResult<ComputeHost>> =>
    sendApiRequest(
      () =>
        client.request("patch", "/admin/compute-hosts/{computeHostId}", {
          body,
          params: { path: { computeHostId } },
        }),
      (value) => value,
    ),
  updateTemplate: (templateId: string, isEnabled: boolean): Promise<ApiResult<AdminTemplate>> =>
    sendApiRequest(
      () =>
        client.request("patch", "/admin/templates/{templateId}", {
          body: { enabled: isEnabled },
          params: { path: { templateId } },
        }),
      (value) => value,
    ),
});

const hostAdmin = createHostAdmin(browserApiClient);

const createInstancePowerApi = (client: ApiClient): InstancePowerPort => ({
  start: (instanceId: string, key: string): Promise<ApiResult<Operation>> =>
    startInstance(client, instanceId, key),
});

type WireInstance = components["schemas"]["Instance"];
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
    () => requestSizes(client),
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

const requestHosts = (
  client: ApiClient,
): Promise<
  ApiResponse<paths["/admin/compute-hosts"]["get"]["responses"][200]["content"]["application/json"]>
> => client.request("get", "/admin/compute-hosts");

const requestSizes = (
  client: ApiClient,
): Promise<
  ApiResponse<paths["/catalog/sizes"]["get"]["responses"][200]["content"]["application/json"]>
> => client.request("get", "/catalog/sizes");

const instancesKey = (owner: QueryOwner): QueryKey => ownerQueryKey("compute", owner, "instances");
const instanceKey = (owner: QueryOwner, instanceId: string): QueryKey => [
  ...instancesKey(owner),
  instanceId,
];
const connectionKey = (owner: QueryOwner, instanceId: string): QueryKey => [
  ...ownerQueryKey("compute", owner, "connection"),
  instanceId,
];
const templateCatalogKey = ["compute", "catalog", "templates"] as const;
const sizeCatalogKey = ["compute", "catalog", "sizes"] as const;
const hostKey = ["compute", "admin-hosts"] as const;
const templateKey = ["compute", "admin-templates"] as const;

const instancesOptions = (owner: QueryOwner): ApiQueryOptions<readonly ComputeInstance[]> =>
  apiQueryOptions(instancesKey(owner), () => listInstances(browserApiClient, owner.id));

const instanceOptions = (owner: QueryOwner, instanceId: string): ApiQueryOptions<ComputeInstance> =>
  apiQueryOptions(instanceKey(owner, instanceId), () => getInstance(browserApiClient, instanceId));

const connectionOptions = (
  owner: QueryOwner,
  instanceId: string,
): ApiQueryOptions<InstanceConnection> =>
  apiQueryOptions(connectionKey(owner, instanceId), () =>
    getConnection(browserApiClient, instanceId),
  );

const templateCatalogOptions = (): ApiQueryOptions<readonly InstanceTemplate[]> =>
  apiQueryOptions(templateCatalogKey, () => listTemplates(browserApiClient));

const sizeCatalogOptions = (): ApiQueryOptions<readonly InstanceSize[]> =>
  apiQueryOptions(sizeCatalogKey, () => listSizes(browserApiClient));

const hostsOptions = (): ApiQueryOptions<readonly ComputeHost[]> =>
  apiQueryOptions(hostKey, () => hostAdmin.listHosts());

const adminTemplatesOptions = (): ApiQueryOptions<readonly AdminTemplate[]> =>
  apiQueryOptions(templateKey, () => hostAdmin.listTemplates());

const computeKeys = {
  instances: instancesKey,
  instance: instanceKey,
  connection: connectionKey,
  templateCatalog: templateCatalogKey,
  sizeCatalog: sizeCatalogKey,
  hosts: hostKey,
  adminTemplates: templateKey,
} as const;

export type {
  AdminTemplate,
  ComputeHost,
  ComputeInstance,
  ComputePort,
  CreateInstanceInput,
  HostAdmin,
  HostResources,
  InstanceConnection,
  InstancePowerPort,
  InstanceSize,
  InstanceTemplate,
  TemplateSource,
};

export {
  adminTemplatesOptions,
  computeKeys,
  connectionOptions,
  createHostAdmin,
  createInstancePowerApi,
  createInstancesApi,
  hostAdmin,
  hostsOptions,
  instanceOptions,
  instancesOptions,
  sizeCatalogOptions,
  templateCatalogOptions,
};
