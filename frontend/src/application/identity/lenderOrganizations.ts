import type { GoogleAccounts } from "../../domain/identity/organization.ts";
import type { ApiFailure, ApiResult } from "../api/ApiResult.ts";
import type { LendingAdminPort, LendingTerms } from "../lending/lendingAdmin.ts";
import type { GitHubOrgRef, Organization, OrganizationMember } from "./organizations.ts";

export interface GitHubInstallation {
  readonly githubOrg: GitHubOrgRef;
  readonly organizationId: string | undefined;
}

export interface GitHubConversionPreview {
  readonly confirmation: string;
  readonly removedMembers: readonly OrganizationMember[];
  readonly organizationAdminCount: number;
  readonly unusedInvitationCount: number;
}

export interface OrganizationApproval {
  readonly googleAccounts: GoogleAccounts;
  readonly workspaceMembersCanCreateOrganizations: boolean;
}

export type OrganizationSettingsUpdate = Partial<OrganizationApproval>;

/** 貸し手だけが行う組織の API（`/admin/organizations`、`/admin/github-installations`）。 */
export interface LenderOrganizationPort {
  readonly list: () => Promise<ApiResult<readonly Organization[]>>;
  readonly approve: (
    organizationId: string,
    approval: OrganizationApproval,
  ) => Promise<ApiResult<Organization>>;
  readonly updateSettings: (
    organizationId: string,
    settings: OrganizationSettingsUpdate,
  ) => Promise<ApiResult<Organization>>;
  readonly reject: (organizationId: string) => Promise<ApiResult<undefined>>;
  readonly listInstallations: () => Promise<ApiResult<readonly GitHubInstallation[]>>;
  readonly createGitHubOrganization: (githubOrgId: string) => Promise<ApiResult<Organization>>;
  readonly previewConversion: (
    organizationId: string,
  ) => Promise<ApiResult<GitHubConversionPreview>>;
  readonly convertToGitHub: (
    organizationId: string,
    githubOrgId: string,
    confirmation: string,
  ) => Promise<ApiResult<Organization>>;
}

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
