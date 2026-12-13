import type { ApiFailure } from "../../api/client.ts";
import { browserApiClient } from "../../api/client.ts";
import type {
  GitHubConversionPreview as ApiGitHubConversionPreview,
  GitHubInstallation as ApiGitHubInstallation,
  LenderOrganizationPort as ApiLenderOrganizationPort,
  OrganizationApproval as ApiOrganizationApproval,
  OrganizationSettingsUpdate as ApiOrganizationSettingsUpdate,
} from "../../api/identity.ts";
import { createLenderOrganizationApi } from "../../api/identity.ts";
import { lendingAdmin } from "../../api/lending.ts";
import type { LendingAdminPort, LendingTerms } from "../lending/public.ts";

export type GitHubInstallation = ApiGitHubInstallation;

export type GitHubConversionPreview = ApiGitHubConversionPreview;

export type OrganizationApproval = ApiOrganizationApproval;

export type OrganizationSettingsUpdate = ApiOrganizationSettingsUpdate;

/** 貸し手だけが行う組織の API（`/admin/organizations`、`/admin/github-installations`）。 */
export type LenderOrganizationPort = ApiLenderOrganizationPort;

/** 承認と貸出の作成の結果。貸出だけ失敗したら、承認済みで貸出のない組織として扱う。 */
export type ApprovalOutcome =
  | { readonly kind: "lent" }
  | { readonly kind: "approvalFailed"; readonly failure: ApiFailure }
  | { readonly kind: "lendingFailed"; readonly failure: ApiFailure };

export interface LenderOrganizationUseCases extends LenderOrganizationPort {
  /** 承認と貸出の作成を順に送る（ADR 2026-11-20-organization-api）。 */
  readonly approveAndLend: (
    organizationId: string,
    approval: OrganizationApproval,
    terms: LendingTerms,
  ) => Promise<ApprovalOutcome>;
  /** 承認済みで貸出のない組織に、貸出だけを付け直す。 */
  readonly attachLending: (organizationId: string, terms: LendingTerms) => Promise<ApprovalOutcome>;
}

export const createLenderOrganizationUseCases = (
  organizations: LenderOrganizationPort,
  lendings: Pick<LendingAdminPort, "createForOrganization">,
): LenderOrganizationUseCases => {
  const attachLending = async (
    organizationId: string,
    terms: LendingTerms,
  ): Promise<ApprovalOutcome> => {
    const lending = await lendings.createForOrganization(organizationId, terms);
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
    const approved = await organizations.approve(organizationId, approval);
    if (approved.kind !== "success") {
      return { failure: approved, kind: "approvalFailed" };
    }
    return attachLending(organizationId, terms);
  };
  return { ...organizations, approveAndLend, attachLending };
};

export const lenderOrganizations = createLenderOrganizationUseCases(
  createLenderOrganizationApi(browserApiClient),
  lendingAdmin,
);
