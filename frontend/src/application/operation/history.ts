import type { ApiResult } from "../api/ApiResult.ts";
import {
  canRetryOperation,
  type GenerateIdempotencyKey,
  type Operation,
  type OperationStatus,
  prepareOperationSubmission,
  type SubmitOperation,
} from "./operation.ts";

export type OperationKind =
  | "create_instance"
  | "start_instance"
  | "stop_instance"
  | "delete_instance"
  | "create_endpoint"
  | "delete_endpoint"
  | "pause_lending"
  | "resume_lending"
  | "terminate_lending";

export interface OperationFilters {
  readonly lendingId?: string;
  readonly kind?: OperationKind;
  readonly status?: OperationStatus;
}

export interface OperationHistoryPort {
  readonly list: (filters: OperationFilters) => Promise<ApiResult<readonly Operation[]>>;
  readonly get: (operationId: string) => Promise<ApiResult<Operation>>;
  readonly retry: (operationId: string, key: string) => Promise<ApiResult<Operation>>;
}

export interface OperationHistory {
  readonly list: OperationHistoryPort["list"];
  readonly get: OperationHistoryPort["get"];
  readonly prepareRetry: (operation: Operation) => SubmitOperation | undefined;
}

export const createOperationHistory = (
  port: OperationHistoryPort,
  generateKey: GenerateIdempotencyKey,
): OperationHistory => ({
  get: port.get,
  list: port.list,
  prepareRetry: (operation: Operation): SubmitOperation | undefined => {
    if (!canRetryOperation(operation, "owner")) {
      return undefined;
    }
    return prepareOperationSubmission(generateKey, (key) => port.retry(operation.id, key));
  },
});
