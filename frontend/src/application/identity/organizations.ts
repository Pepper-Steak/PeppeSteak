import type {
  GoogleAccounts,
  MembershipRoute,
  OrganizationKind,
  OrganizationStatus,
} from "../../domain/identity/organization.ts";
import type { ApiResult } from "../api/ApiResult.ts";

export interface GitHubOrgRef {
  readonly id: string;
  readonly name: string;
}

export interface Organization {
  readonly id: string;
  readonly kind: OrganizationKind;
  readonly name: string;
  readonly purpose: string | undefined;
  readonly status: OrganizationStatus;
  readonly applicantId: string | undefined;
  readonly googleAccounts: GoogleAccounts | undefined;
  readonly workspaceMembersCanCreateOrganizations: boolean;
  readonly githubOrg: GitHubOrgRef | undefined;
  readonly memberCount: number;
  readonly createdAt: string;
}

export interface OrganizationMembership {
  readonly route: MembershipRoute;
  readonly active: boolean;
  readonly verifiedAt: string | undefined;
}

export interface OrganizationMember {
  readonly userId: string;
  readonly displayName: string;
  readonly organizationAdmin: boolean;
  readonly organizationAdminAssigned: boolean;
  readonly active: boolean;
  readonly memberships: readonly OrganizationMembership[];
}

export interface GitHubUser {
  readonly avatarUrl: string;
  readonly id: string;
  readonly login: string;
  readonly name: string | undefined;
}

export interface IssuedInvitation {
  readonly userId: string;
  readonly displayName: string;
  readonly token: string;
  readonly expiresAt: string;
}

export interface OrganizationApplication {
  readonly name: string;
  readonly purpose: string;
  readonly googleAccounts: GoogleAccounts;
}

/** 借り手と組織の管理者が使う組織の API（`/organizations/...`）。 */
export interface OrganizationPort {
  readonly list: () => Promise<ApiResult<readonly Organization[]>>;
  readonly apply: (application: OrganizationApplication) => Promise<ApiResult<Organization>>;
  readonly withdraw: (organizationId: string) => Promise<ApiResult<undefined>>;
  readonly listMembers: (
    organizationId: string,
  ) => Promise<ApiResult<readonly OrganizationMember[]>>;
  readonly invite: (
    organizationId: string,
    displayName: string,
  ) => Promise<ApiResult<IssuedInvitation>>;
  readonly lookupGitHubUser: (
    organizationId: string,
    username: string,
  ) => Promise<ApiResult<GitHubUser>>;
  readonly addGitHubMember: (
    organizationId: string,
    githubUserId: string,
  ) => Promise<ApiResult<OrganizationMember>>;
  readonly setAdmin: (
    organizationId: string,
    userId: string,
    isAdmin: boolean,
  ) => Promise<ApiResult<OrganizationMember>>;
  readonly removeMember: (organizationId: string, userId: string) => Promise<ApiResult<undefined>>;
}

/** 入力の前後の空白を除いてから API に渡す。それ以外はそのまま port を使う。 */
export const createOrganizationUseCases = (port: OrganizationPort): OrganizationPort => ({
  ...port,
  invite: (organizationId: string, displayName: string): Promise<ApiResult<IssuedInvitation>> =>
    port.invite(organizationId, displayName.trim()),
  lookupGitHubUser: (organizationId: string, username: string): Promise<ApiResult<GitHubUser>> =>
    port.lookupGitHubUser(organizationId, username.trim()),
});
