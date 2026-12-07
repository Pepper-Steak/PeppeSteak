import type { ApiResult } from "../api/ApiResult.ts";
import type { GenerateIdempotencyKey, Operation, SubmitOperation } from "./operation.ts";
import { prepareOperationSubmission } from "./operation.ts";

export interface OperationReadPort {
  readonly list: (borrowerId: string) => Promise<ApiResult<readonly Operation[]>>;
  readonly retry: (operationId: string, key: string) => Promise<ApiResult<Operation>>;
}

export interface OperationReads extends Omit<OperationReadPort, "retry"> {
  readonly retry: (operationId: string) => SubmitOperation;
}

export const createOperationReads = (
  port: OperationReadPort,
  generateKey: GenerateIdempotencyKey,
): OperationReads => ({
  list: port.list,
  retry: (operationId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.retry(operationId, key)),
});
