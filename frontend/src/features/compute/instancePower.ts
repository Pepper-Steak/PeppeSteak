import type { InstancePowerPort as ApiInstancePowerPort } from "../../api/compute.ts";
import {
  type GenerateIdempotencyKey,
  prepareOperationSubmission,
  type SubmitOperation,
} from "../operation/public.ts";

export type InstancePowerPort = ApiInstancePowerPort;

export const createPrepareInstanceStart =
  (
    port: InstancePowerPort,
    generateKey: GenerateIdempotencyKey,
  ): ((instanceId: string) => SubmitOperation) =>
  (instanceId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.start(instanceId, key));
