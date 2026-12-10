import type { LendingTermsPatch } from "../../domain/lending/lendingTerms.ts";
import type { ApiResult } from "../api/ApiResult.ts";
import {
  type GenerateIdempotencyKey,
  type Operation,
  prepareOperationSubmission,
  type SubmitOperation,
} from "../operation/operation.ts";

type LendingStatus = "active" | "paused" | "terminating" | "terminated";
interface Quota {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
  readonly instanceCount: number;
  readonly publicNameCount: number;
}
interface BorrowerLending {
  readonly expiresAt: string;
  readonly limits: Quota;
  readonly id: string;
  readonly borrowerId: string;
  readonly borrowerKind: "user" | "organization";
  readonly status: LendingStatus;
  readonly usage: Quota;
  readonly name?: string | undefined;
}
interface BorrowerInstance {
  readonly id: string;
  readonly name: string;
  readonly configuredDiskGiB: number | undefined;
  readonly power: "running" | "stopped" | "unknown";
}
type LendingAction =
  | { readonly kind: "pause" | "resume"; readonly lendingId: string }
  | { readonly kind: "delete"; readonly instanceId: string };

interface LenderBorrowersPort {
  readonly list: () => Promise<ApiResult<readonly BorrowerLending[]>>;
  readonly get: (lendingId: string) => Promise<ApiResult<BorrowerLending>>;
  readonly instances: (lendingId: string) => Promise<ApiResult<readonly BorrowerInstance[]>>;
  readonly updateTerms: (
    lendingId: string,
    patch: LendingTermsPatch,
  ) => Promise<ApiResult<BorrowerLending>>;
  readonly act: (action: LendingAction, key: string) => Promise<ApiResult<Operation>>;
}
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
  instances: port.instances,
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
