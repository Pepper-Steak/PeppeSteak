import { browserApiClient } from "../../api/client.ts";
import type {
  ComputePort as ApiComputePort,
  CreateInstanceInput as ApiCreateInstanceInput,
  InstanceConnection as ApiInstanceConnection,
  InstanceSize as ApiInstanceSize,
  InstanceTemplate as ApiInstanceTemplate,
} from "../../api/compute.ts";
import { createInstancesApi } from "../../api/compute.ts";
import type { GenerateIdempotencyKey, SubmitOperation } from "../operation/public.ts";
import { generateIdempotencyKey, prepareOperationSubmission } from "../operation/public.ts";

export type {
  ComputeInstance,
  InstanceLifecycle,
  ObservedPowerState,
} from "./instance.ts";

export type InstanceTemplate = ApiInstanceTemplate;

export type InstanceSize = ApiInstanceSize;

export type InstanceConnection = ApiInstanceConnection;

export type CreateInstanceInput = ApiCreateInstanceInput;

export type ComputePort = ApiComputePort;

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
  listInstances: port.listInstances,
  listSizes: port.listSizes,
  listTemplates: port.listTemplates,
  startInstance: (instanceId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.startInstance(instanceId, key)),
  stopInstance: (instanceId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.stopInstance(instanceId, key)),
  updateKeyLookup: port.updateKeyLookup,
});

export const compute = createComputeUseCases(
  createInstancesApi(browserApiClient),
  generateIdempotencyKey,
);
