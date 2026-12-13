import { httpStatus } from "../../api/apiErrors.ts";
import type { ApiResult } from "../../api/client.ts";
import {
  type BorrowerLending,
  type LendingLimits,
  type LendingTermsPatch,
  lenderBorrowerApi,
} from "../../api/lending.ts";

interface GuardedTermsUpdate {
  readonly before: BorrowerLending;
  readonly patch: LendingTermsPatch;
}

type TermsRequests = Pick<typeof lenderBorrowerApi, "get" | "updateTerms">;

const areLimitsEqual = (a: LendingLimits, b: LendingLimits): boolean =>
  a.cpuCores === b.cpuCores &&
  a.memoryMiB === b.memoryMiB &&
  a.storageGiB === b.storageGiB &&
  a.instanceCount === b.instanceCount &&
  a.publicNameCount === b.publicNameCount;

const updateLendingTerms = async (
  { before, patch }: GuardedTermsUpdate,
  requests: TermsRequests = lenderBorrowerApi,
): Promise<ApiResult<BorrowerLending>> => {
  const current = await requests.get(before.id);
  if (current.kind !== "success") {
    return current;
  }
  const { expiresAt, limits } = current.data;
  if (
    (patch.expiresAt !== undefined && Date.parse(expiresAt) !== Date.parse(before.expiresAt)) ||
    (patch.limits !== undefined && !areLimitsEqual(limits, before.limits))
  ) {
    return {
      code: "request.concurrent_update",
      errors: [],
      kind: "problem",
      status: httpStatus.conflict,
    };
  }
  return requests.updateTerms(before.id, patch);
};

export type { GuardedTermsUpdate, TermsRequests };
export { updateLendingTerms };
