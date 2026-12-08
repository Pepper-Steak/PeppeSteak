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

/** 終了していない貸出を持つ組織の ID。承認済みで貸出のない組織を見分けるのに使う。 */
export const organizationsWithLending = (
  lendings: readonly LendingSummary[],
): ReadonlySet<string> =>
  new Set(
    lendings
      .filter(
        (lending) => lending.borrowerKind === "organization" && lending.status !== "terminated",
      )
      .map((lending) => lending.borrowerId),
  );
