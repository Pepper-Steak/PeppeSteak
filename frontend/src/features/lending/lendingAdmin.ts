import type {
  LendingAdminPort as ApiLendingAdminPort,
  LendingStatus as ApiLendingStatus,
  LendingSummary as ApiLendingSummary,
  LendingTerms as ApiLendingTerms,
} from "../../api/lending.ts";

export type LendingStatus = ApiLendingStatus;

export type LendingSummary = ApiLendingSummary;

export type LendingTerms = ApiLendingTerms;

/** 貸し手が貸出を一覧し、借り手に貸出を付ける API（`/admin/lendings`）。 */
export type LendingAdminPort = ApiLendingAdminPort;

export type OngoingLendingStatus = Exclude<LendingStatus, "terminated">;

/** 終了していない貸出の状態を組織ごとに返す。 */
export const organizationLendingStatuses = (
  lendings: readonly LendingSummary[],
): ReadonlyMap<string, OngoingLendingStatus> => {
  const statuses = new Map<string, OngoingLendingStatus>();
  for (const lending of lendings) {
    if (lending.borrowerKind === "organization" && lending.status !== "terminated") {
      statuses.set(lending.borrowerId, lending.status);
    }
  }
  return statuses;
};
