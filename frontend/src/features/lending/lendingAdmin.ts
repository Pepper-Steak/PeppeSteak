import type { LendingStatus, LendingSummary } from "../../api/lending.ts";

export type OngoingLendingStatus = LendingStatus;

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
