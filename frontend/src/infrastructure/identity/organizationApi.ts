import type { ApiResult } from "../../application/api/ApiResult.ts";
import type {
  GitHubConversionPreview,
  GitHubInstallation,
  LenderOrganizationPort,
  OrganizationApproval,
  OrganizationSettingsUpdate,
} from "../../application/identity/lenderOrganizations.ts";
import type {
  GitHubUser,
  IssuedInvitation,
  Organization,
  OrganizationApplication,
  OrganizationMember,
  OrganizationPort,
} from "../../application/identity/organizations.ts";
import type { GoogleAccounts } from "../../domain/identity/organization.ts";
import { type ApiClient, sendApiRequest, sendEmptyApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";

type Schemas = components["schemas"];

const toGoogleAccounts = (
  policy: Schemas["GoogleAccountPolicy"] | undefined,
): GoogleAccounts | undefined => {
  if (policy === undefined) {
    return undefined;
  }
  return { domain: policy.domain, mode: policy.mode };
};

const fromGoogleAccounts = ({ mode, domain }: GoogleAccounts): Schemas["GoogleAccountPolicy"] => {
  if (domain === undefined) {
    return { mode };
  }
  return { domain, mode };
};

const toOrganization = (wire: Schemas["Organization"]): Organization => ({
  applicantId: wire.applicantId,
  createdAt: wire.createdAt,
  githubOrg: wire.githubOrg,
  googleAccounts: toGoogleAccounts(wire.googleAccounts),
  id: wire.id,
  kind: wire.kind,
  memberCount: wire.memberCount,
  name: wire.name,
  purpose: wire.purpose,
  status: wire.status,
  workspaceMembersCanCreateOrganizations: wire.workspaceMembersCanCreateOrganizations ?? false,
});

const toMember = (wire: Schemas["OrganizationMember"]): OrganizationMember => ({
  active: wire.active,
  displayName: wire.displayName,
  memberships: wire.memberships.map(({ route, active, verifiedAt }) => ({
    active,
    route,
    verifiedAt: verifiedAt ?? undefined,
  })),
  organizationAdmin: wire.organizationAdmin,
  organizationAdminAssigned: wire.organizationAdminAssigned,
  userId: wire.userId,
});

const toGitHubUser = ({ avatarUrl, id, login, name }: Schemas["GitHubUser"]): GitHubUser => ({
  avatarUrl,
  id,
  login,
  name: name ?? undefined,
});

const toInvitation = ({
  userId,
  displayName,
  invitation,
}: Schemas["OrganizationInvitation"]): IssuedInvitation => ({
  displayName,
  expiresAt: invitation.expiresAt,
  token: invitation.token,
  userId,
});

const toInstallation = ({
  githubOrg,
  organizationId,
}: Schemas["GitHubInstallation"]): GitHubInstallation => ({
  githubOrg,
  organizationId: organizationId ?? undefined,
});

const toPreview = (wire: Schemas["GitHubConversionPreview"]): GitHubConversionPreview => ({
  confirmation: wire.confirmation,
  organizationAdminCount: wire.organizationAdminCount,
  removedMembers: wire.removedMembers.map(toMember),
  unusedInvitationCount: wire.unusedInvitationCount,
});

const organizationPath = (organizationId: string): { path: { organizationId: string } } => ({
  path: { organizationId },
});

type MemberRequests = Pick<
  OrganizationPort,
  "addGitHubMember" | "invite" | "listMembers" | "lookupGitHubUser" | "removeMember" | "setAdmin"
>;

const createMemberRequests = (client: ApiClient): MemberRequests => ({
  addGitHubMember: (
    organizationId: string,
    githubUserId: string,
  ): Promise<ApiResult<OrganizationMember>> =>
    sendApiRequest(
      () =>
        client.request("post", "/organizations/{organizationId}/members", {
          body: { githubUserId },
          params: organizationPath(organizationId),
        }),
      toMember,
    ),
  invite: (organizationId: string, displayName: string): Promise<ApiResult<IssuedInvitation>> =>
    sendApiRequest(
      () =>
        client.request("post", "/organizations/{organizationId}/invitations", {
          body: { displayName },
          params: organizationPath(organizationId),
        }),
      toInvitation,
    ),
  listMembers: (organizationId: string): Promise<ApiResult<readonly OrganizationMember[]>> =>
    sendApiRequest(
      () =>
        client.request("get", "/organizations/{organizationId}/members", {
          params: organizationPath(organizationId),
        }),
      ({ items }) => items.map(toMember),
    ),
  lookupGitHubUser: (organizationId: string, username: string): Promise<ApiResult<GitHubUser>> =>
    sendApiRequest(
      () =>
        client.request("get", "/organizations/{organizationId}/github-users/{username}", {
          params: { path: { organizationId, username } },
        }),
      toGitHubUser,
    ),
  removeMember: (organizationId: string, userId: string): Promise<ApiResult<undefined>> =>
    sendEmptyApiRequest(() =>
      client.request("delete", "/organizations/{organizationId}/members/{userId}", {
        params: { path: { organizationId, userId } },
      }),
    ),
  setAdmin: (
    organizationId: string,
    userId: string,
    isAdmin: boolean,
  ): Promise<ApiResult<OrganizationMember>> =>
    sendApiRequest(
      () =>
        client.request("patch", "/organizations/{organizationId}/members/{userId}", {
          body: { organizationAdmin: isAdmin },
          params: { path: { organizationId, userId } },
        }),
      toMember,
    ),
});

const createOrganizationApi = (client: ApiClient): OrganizationPort => ({
  ...createMemberRequests(client),
  apply: ({
    name,
    purpose,
    googleAccounts,
  }: OrganizationApplication): Promise<ApiResult<Organization>> =>
    sendApiRequest(
      () =>
        client.request("post", "/organizations", {
          body: { googleAccounts: fromGoogleAccounts(googleAccounts), name, purpose },
        }),
      toOrganization,
    ),
  list: (): Promise<ApiResult<readonly Organization[]>> =>
    sendApiRequest(
      () => client.request("get", "/organizations"),
      ({ items }) => items.map(toOrganization),
    ),
  withdraw: (organizationId: string): Promise<ApiResult<undefined>> =>
    sendEmptyApiRequest(() =>
      client.request("delete", "/organizations/{organizationId}", {
        params: organizationPath(organizationId),
      }),
    ),
});

type GitHubRequests = Pick<
  LenderOrganizationPort,
  "convertToGitHub" | "createGitHubOrganization" | "listInstallations" | "previewConversion"
>;

const createGitHubRequests = (client: ApiClient): GitHubRequests => ({
  convertToGitHub: (
    organizationId: string,
    githubOrgId: string,
    confirmation: string,
  ): Promise<ApiResult<Organization>> =>
    sendApiRequest(
      () =>
        client.request("post", "/admin/organizations/{organizationId}/github-conversion", {
          body: { confirmation, githubOrgId },
          params: organizationPath(organizationId),
        }),
      toOrganization,
    ),
  createGitHubOrganization: (githubOrgId: string): Promise<ApiResult<Organization>> =>
    sendApiRequest(
      () => client.request("post", "/admin/organizations", { body: { githubOrgId } }),
      toOrganization,
    ),
  listInstallations: (): Promise<ApiResult<readonly GitHubInstallation[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/github-installations"),
      ({ items }) => items.map(toInstallation),
    ),
  previewConversion: (organizationId: string): Promise<ApiResult<GitHubConversionPreview>> =>
    sendApiRequest(
      () =>
        client.request("get", "/admin/organizations/{organizationId}/github-conversion", {
          params: organizationPath(organizationId),
        }),
      toPreview,
    ),
});

const settingsBody = ({
  googleAccounts,
  workspaceMembersCanCreateOrganizations,
}: OrganizationApproval): Schemas["ApproveOrganizationRequest"] => ({
  googleAccounts: fromGoogleAccounts(googleAccounts),
  workspaceMembersCanCreateOrganizations,
});

const updateBody = (settings: OrganizationSettingsUpdate): Schemas["UpdateOrganizationRequest"] => {
  const body: Schemas["UpdateOrganizationRequest"] = {};
  if (settings.googleAccounts !== undefined) {
    body.googleAccounts = fromGoogleAccounts(settings.googleAccounts);
  }
  if (settings.workspaceMembersCanCreateOrganizations !== undefined) {
    body.workspaceMembersCanCreateOrganizations = settings.workspaceMembersCanCreateOrganizations;
  }
  return body;
};

const createLenderOrganizationApi = (client: ApiClient): LenderOrganizationPort => ({
  ...createGitHubRequests(client),
  approve: (
    organizationId: string,
    approval: OrganizationApproval,
  ): Promise<ApiResult<Organization>> =>
    sendApiRequest(
      () =>
        client.request("post", "/admin/organizations/{organizationId}/approve", {
          body: settingsBody(approval),
          params: organizationPath(organizationId),
        }),
      toOrganization,
    ),
  list: (): Promise<ApiResult<readonly Organization[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/organizations"),
      ({ items }) => items.map(toOrganization),
    ),
  updateSettings: (
    organizationId: string,
    settings: OrganizationSettingsUpdate,
  ): Promise<ApiResult<Organization>> =>
    sendApiRequest(
      () =>
        client.request("patch", "/admin/organizations/{organizationId}", {
          body: updateBody(settings),
          params: organizationPath(organizationId),
        }),
      toOrganization,
    ),
  reject: (organizationId: string): Promise<ApiResult<undefined>> =>
    sendEmptyApiRequest(() =>
      client.request("post", "/admin/organizations/{organizationId}/reject", {
        params: organizationPath(organizationId),
      }),
    ),
});

export { createLenderOrganizationApi, createOrganizationApi };
