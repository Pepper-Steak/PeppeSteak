import { browserApiClient } from "../../api/client.ts";
import type {
  LendingEndImpact as ApiLendingEndImpact,
  LendingEndPort as ApiLendingEndPort,
} from "../../api/lending.ts";
import { createLendingEndApi } from "../../api/lending.ts";
import {
  type GenerateIdempotencyKey,
  generateIdempotencyKey,
  prepareOperationSubmission,
  type SubmitOperation,
} from "../operation/public.ts";

type LendingEndImpact = ApiLendingEndImpact;

type LendingEndPort = ApiLendingEndPort;

interface LendingEndUseCases {
  readonly prepare: (lendingId: string) => SubmitOperation;
}

const createLendingEndUseCases = (
  port: LendingEndPort,
  generateKey: GenerateIdempotencyKey,
): LendingEndUseCases => ({
  prepare: (lendingId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.end(lendingId, key)),
});

export type { LendingEndImpact, LendingEndPort, LendingEndUseCases };
export { createLendingEndUseCases };

export const lendingEnd = createLendingEndUseCases(
  createLendingEndApi(browserApiClient),
  generateIdempotencyKey,
);
