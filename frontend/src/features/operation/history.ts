import { browserApiClient } from "../../api/client.ts";
import type {
  HistoryLending as ApiHistoryLending,
  HistoryResourceKind as ApiHistoryResourceKind,
  NamedHistoryResource as ApiNamedHistoryResource,
  OperationFilters as ApiOperationFilters,
  OperationHistoryPort as ApiOperationHistoryPort,
  OperationKind as ApiOperationKind,
} from "../../api/operation.ts";
import { createOperationHistoryApi } from "../../api/operation.ts";
import { generateIdempotencyKey } from "./browserOperationPorts.ts";
import {
  canRetryOperation,
  type GenerateIdempotencyKey,
  type Operation,
  prepareOperationSubmission,
  type SubmitOperation,
} from "./operation.ts";

export type OperationKind = ApiOperationKind;

export type OperationFilters = ApiOperationFilters;

export type NamedHistoryResource = ApiNamedHistoryResource;

export type HistoryLending = ApiHistoryLending;

export type HistoryResourceKind = ApiHistoryResourceKind;

export type OperationHistoryPort = ApiOperationHistoryPort;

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

export const operationHistory = createOperationHistory(
  createOperationHistoryApi(browserApiClient),
  generateIdempotencyKey,
);
