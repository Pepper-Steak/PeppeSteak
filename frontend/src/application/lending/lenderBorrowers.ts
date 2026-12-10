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
  readonly act: (action: LendingAction, key: string) => Promise<ApiResult<Operation>>;
}
interface LenderBorrowers extends Omit<LenderBorrowersPort, "act"> {
  readonly prepare: (action: LendingAction) => SubmitOperation;
}

const createLenderBorrowers = (
  port: LenderBorrowersPort,
  key: GenerateIdempotencyKey,
): LenderBorrowers => ({
  get: port.get,
  instances: port.instances,
  list: port.list,
  prepare: (action: LendingAction): SubmitOperation =>
    prepareOperationSubmission(key, (idempotency) => port.act(action, idempotency)),
});

export type {
  BorrowerInstance,
  BorrowerLending,
  LenderBorrowers,
  LenderBorrowersPort,
  LendingAction,
  LendingStatus,
  Quota,
};
export { createLenderBorrowers };
