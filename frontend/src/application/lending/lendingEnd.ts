import type { ApiResult } from "../api/ApiResult.ts";
import {
  type GenerateIdempotencyKey,
  type Operation,
  prepareOperationSubmission,
  type SubmitOperation,
} from "../operation/operation.ts";

interface LendingEndImpact {
  readonly name: string;
  readonly id: string;
  readonly status: "active" | "paused" | "terminating" | "terminated";
  readonly instances: readonly string[];
  readonly publications: readonly string[];
}

interface LendingEndPort {
  readonly impact: (lendingId: string) => Promise<ApiResult<LendingEndImpact>>;
  readonly end: (lendingId: string, key: string) => Promise<ApiResult<Operation>>;
}

interface LendingEndUseCases {
  readonly impact: LendingEndPort["impact"];
  readonly prepare: (lendingId: string) => SubmitOperation;
}

const createLendingEndUseCases = (
  port: LendingEndPort,
  generateKey: GenerateIdempotencyKey,
): LendingEndUseCases => ({
  impact: port.impact,
  prepare: (lendingId: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => port.end(lendingId, key)),
});

export type { LendingEndImpact, LendingEndPort, LendingEndUseCases };
export { createLendingEndUseCases };
