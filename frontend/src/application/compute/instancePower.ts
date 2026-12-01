import type { ApiResult } from "../api/ApiResult.ts";
import {
  type GenerateIdempotencyKey,
  type Operation,
  prepareOperationSubmission,
  type SubmitOperation,
} from "../operation/operation.ts";

export interface InstancePowerPort {
  readonly start: (instanceId: string, key: string) => Promise<ApiResult<Operation>>;
}

export const createPrepareInstanceStart =
  (
    port: InstancePowerPort,
    generateKey: GenerateIdempotencyKey,
  ): ((instanceId: string) => SubmitOperation) =>
  (instanceId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.start(instanceId, key));
