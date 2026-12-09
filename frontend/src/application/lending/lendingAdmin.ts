import type { LendingLimits } from "../../domain/lending/lendingTerms.ts";
import type { ApiResult } from "../api/ApiResult.ts";

export type LendingStatus = "active" | "paused" | "terminating" | "terminated";

export interface LendingSummary {
  readonly id: string;
  readonly borrowerKind: "user" | "organization";
  readonly borrowerId: string;
  readonly status: LendingStatus;
  readonly expiresAt: string;
}

export interface LendingTerms {
  readonly limits: LendingLimits;
  readonly expiresAt: string;
}

/** 貸し手が貸出を一覧し、借り手に貸出を付ける API（`/admin/lendings`）。 */
export interface LendingAdminPort {
  readonly list: () => Promise<ApiResult<readonly LendingSummary[]>>;
  readonly createForOrganization: (
    organizationId: string,
    terms: LendingTerms,
  ) => Promise<ApiResult<LendingSummary>>;
}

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
