import type { ApiResult } from "../../api/client.ts";
import { browserApiClient } from "../../api/client.ts";
import type {
  BorrowerInstance as ApiBorrowerInstance,
  BorrowerLending as ApiBorrowerLending,
  LenderBorrowersPort as ApiLenderBorrowersPort,
  LendingAction as ApiLendingAction,
  LendingStatus as ApiLendingStatus,
  Quota as ApiQuota,
} from "../../api/lending.ts";
import { createLenderBorrowersApi } from "../../api/lending.ts";
import {
  type GenerateIdempotencyKey,
  generateIdempotencyKey,
  prepareOperationSubmission,
  type SubmitOperation,
} from "../operation/public.ts";
import type { LendingTermsPatch } from "./lendingTerms.ts";

type LendingStatus = ApiLendingStatus;
type Quota = ApiQuota;
type BorrowerLending = ApiBorrowerLending;
type BorrowerInstance = ApiBorrowerInstance;
type LendingAction = ApiLendingAction;

type LenderBorrowersPort = ApiLenderBorrowersPort;
interface GuardedTermsUpdate {
  readonly before: BorrowerLending;
  readonly patch: LendingTermsPatch;
}
interface LenderBorrowers extends Omit<LenderBorrowersPort, "act" | "updateTerms"> {
  readonly updateTerms: (update: GuardedTermsUpdate) => Promise<ApiResult<BorrowerLending>>;
  readonly prepare: (action: LendingAction) => SubmitOperation;
}

const areLimitsEqual = (a: Quota, b: Quota): boolean =>
  a.cpuCores === b.cpuCores &&
  a.memoryMiB === b.memoryMiB &&
  a.storageGiB === b.storageGiB &&
  a.instanceCount === b.instanceCount &&
  a.publicNameCount === b.publicNameCount;

const updateTerms = async (
  port: LenderBorrowersPort,
  { before, patch }: GuardedTermsUpdate,
): Promise<ApiResult<BorrowerLending>> => {
  const current = await port.get(before.id);
  if (current.kind !== "success") {
    return current;
  }
  const { expiresAt, limits } = current.data;
  if (
    (patch.expiresAt !== undefined && Date.parse(expiresAt) !== Date.parse(before.expiresAt)) ||
    (patch.limits !== undefined && !areLimitsEqual(limits, before.limits))
  ) {
    return { code: "request.concurrent_update", errors: [], kind: "problem", status: 409 };
  }
  return port.updateTerms(before.id, patch);
};
const createLenderBorrowers = (
  port: LenderBorrowersPort,
  key: GenerateIdempotencyKey,
): LenderBorrowers => ({
  get: port.get,
  list: port.list,
  updateTerms: (update: GuardedTermsUpdate): Promise<ApiResult<BorrowerLending>> =>
    updateTerms(port, update),
  prepare: (action: LendingAction): SubmitOperation =>
    prepareOperationSubmission(key, (idempotency) => port.act(action, idempotency)),
});

export type {
  BorrowerInstance,
  BorrowerLending,
  GuardedTermsUpdate,
  LenderBorrowers,
  LenderBorrowersPort,
  LendingAction,
  LendingStatus,
  Quota,
};
export { createLenderBorrowers };

export const lenderBorrowers = createLenderBorrowers(
  createLenderBorrowersApi(browserApiClient),
  generateIdempotencyKey,
);
