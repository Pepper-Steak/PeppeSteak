import type { ComputeInstance } from "../../domain/compute/instance.ts";
import type { ApiResult } from "../api/ApiResult.ts";
import type { GenerateIdempotencyKey, Operation, SubmitOperation } from "../operation/operation.ts";
import { prepareOperationSubmission } from "../operation/operation.ts";

export type {
  ComputeInstance,
  InstanceLifecycle,
  ObservedPowerState,
} from "../../domain/compute/instance.ts";

export interface InstanceTemplate {
  readonly id: string;
  readonly name: string;
}

export interface InstanceSize {
  readonly id: string;
  readonly name: string;
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
}

export interface InstanceConnection {
  readonly bastionHost: string;
  readonly bastionPort: number;
  readonly bastionUser: string;
  readonly bastionHostKeyFingerprint: string;
  readonly instanceAddress: string;
  readonly instanceUser: string;
  readonly instanceHostKeyFingerprint: string | null;
  readonly status: "preparing" | "ready" | "host_key_unknown";
}

export interface InstanceEndpoint {
  readonly id: string;
  readonly publicName: string;
  readonly instanceId: string;
  readonly port: number;
  readonly dns: "pending" | "ready" | "failed";
  readonly route: "pending" | "ready" | "failed";
  readonly tls: "pending" | "ready" | "failed";
  readonly activeOperationId: string | undefined;
}

export interface CreateInstanceInput {
  readonly name: string;
  readonly templateId: string;
  readonly sizeId: string;
  readonly keyLookupEnabled: boolean;
}

export interface ComputePort {
  readonly listTemplates: () => Promise<ApiResult<readonly InstanceTemplate[]>>;
  readonly listSizes: () => Promise<ApiResult<readonly InstanceSize[]>>;
  readonly listInstances: (borrowerId: string) => Promise<ApiResult<readonly ComputeInstance[]>>;
  readonly getInstance: (instanceId: string) => Promise<ApiResult<ComputeInstance>>;
  readonly getConnection: (instanceId: string) => Promise<ApiResult<InstanceConnection>>;
  readonly listEndpoints: (borrowerId: string) => Promise<ApiResult<readonly InstanceEndpoint[]>>;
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

export interface ComputeUseCases
  extends Omit<
    ComputePort,
    "createInstance" | "startInstance" | "stopInstance" | "deleteInstance"
  > {
  readonly createInstance: (borrowerId: string, input: CreateInstanceInput) => SubmitOperation;
  readonly startInstance: (instanceId: string) => SubmitOperation;
  readonly stopInstance: (instanceId: string) => SubmitOperation;
  readonly deleteInstance: (instanceId: string) => SubmitOperation;
}

export const createComputeUseCases = (
  port: ComputePort,
  generateKey: GenerateIdempotencyKey,
): ComputeUseCases => ({
  createInstance: (borrowerId: string, input: CreateInstanceInput): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.createInstance(borrowerId, input, key)),
  deleteInstance: (instanceId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.deleteInstance(instanceId, key)),
  getConnection: port.getConnection,
  getInstance: port.getInstance,
  listEndpoints: port.listEndpoints,
  listInstances: port.listInstances,
  listSizes: port.listSizes,
  listTemplates: port.listTemplates,
  startInstance: (instanceId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.startInstance(instanceId, key)),
  stopInstance: (instanceId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.stopInstance(instanceId, key)),
  updateKeyLookup: port.updateKeyLookup,
});
