import { browserApiClient } from "../../api/client.ts";
import type { OperationReadPort as ApiOperationReadPort } from "../../api/operation.ts";
import { createOperationReadsApi } from "../../api/operation.ts";
import { generateIdempotencyKey } from "./browserOperationPorts.ts";
import type { GenerateIdempotencyKey, SubmitOperation } from "./operation.ts";
import { prepareOperationSubmission } from "./operation.ts";

export type OperationReadPort = ApiOperationReadPort;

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

export const operations = createOperationReads(
  createOperationReadsApi(browserApiClient),
  generateIdempotencyKey,
);
