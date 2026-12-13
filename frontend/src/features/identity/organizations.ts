import type {
  GitHubOrgRef as ApiGitHubOrgRef,
  GitHubUser as ApiGitHubUser,
  IssuedInvitation as ApiIssuedInvitation,
  Organization as ApiOrganization,
  OrganizationApplication as ApiOrganizationApplication,
  OrganizationMember as ApiOrganizationMember,
  OrganizationMembership as ApiOrganizationMembership,
  OrganizationPort as ApiOrganizationPort,
} from "../../api/identity.ts";

export type GitHubOrgRef = ApiGitHubOrgRef;

export type Organization = ApiOrganization;

export type OrganizationMembership = ApiOrganizationMembership;

export type OrganizationMember = ApiOrganizationMember;

export type GitHubUser = ApiGitHubUser;

export type IssuedInvitation = ApiIssuedInvitation;

export type OrganizationApplication = ApiOrganizationApplication;

/** 借り手と組織の管理者が使う組織の API（`/organizations/...`）。 */
export type OrganizationPort = ApiOrganizationPort;
