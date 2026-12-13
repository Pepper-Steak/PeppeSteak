import type { ApiFailure } from "../../api/client.ts";
import { adminOrganizationApi, type OrganizationApproval } from "../../api/identity.ts";
import { createOrganizationLending, type LendingTerms } from "../../api/lending.ts";

/** 承認と貸出の作成の結果。貸出だけ失敗したら、承認済みで貸出のない組織として扱う。 */
type ApprovalOutcome =
  | { readonly kind: "lent" }
  | { readonly kind: "approvalFailed"; readonly failure: ApiFailure }
  | { readonly kind: "lendingFailed"; readonly failure: ApiFailure };

interface OrganizationApprovalActions {
  /** 承認と貸出の作成を順に送る（ADR 2026-11-20-organization-api）。 */
  readonly approveAndLend: (
    organizationId: string,
    approval: OrganizationApproval,
    terms: LendingTerms,
  ) => Promise<ApprovalOutcome>;
  /** 承認済みで貸出のない組織に、貸出だけを付け直す。 */
  readonly attachLending: (organizationId: string, terms: LendingTerms) => Promise<ApprovalOutcome>;
}

const organizationApprovalActions = (
  approve: typeof adminOrganizationApi.approve,
  createLending: typeof createOrganizationLending,
): OrganizationApprovalActions => {
  const attachLending = async (
    organizationId: string,
    terms: LendingTerms,
  ): Promise<ApprovalOutcome> => {
    const lending = await createLending(organizationId, terms);
    if (lending.kind !== "success") {
      return { failure: lending, kind: "lendingFailed" };
    }
    return { kind: "lent" };
  };
  const approveAndLend = async (
    organizationId: string,
    approval: OrganizationApproval,
    terms: LendingTerms,
  ): Promise<ApprovalOutcome> => {
    const approved = await approve(organizationId, approval);
    if (approved.kind !== "success") {
      return { failure: approved, kind: "approvalFailed" };
    }
    return attachLending(organizationId, terms);
  };
  return { approveAndLend, attachLending };
};

const lenderOrganizations = organizationApprovalActions(
  adminOrganizationApi.approve,
  createOrganizationLending,
);

export type { ApprovalOutcome };
export { lenderOrganizations, organizationApprovalActions };
