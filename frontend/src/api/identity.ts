// biome-ignore-all lint/style/noExcessiveLinesPerFile: ADR に従い、このコンテキストの通信とキャッシュ定義を一箇所に置く。
import type { QueryKey } from "@tanstack/react-query";
import type { ApiResponse, ApiResult } from "./client.ts";
import { type ApiClient, browserApiClient, sendApiRequest, sendEmptyApiRequest } from "./client.ts";
import { ownerQueryKey } from "./queryKeys.ts";
import { type ApiQueryOptions, apiQueryOptions } from "./queryOptions.ts";
import type { components, paths } from "./schema.gen.ts";

interface GitHubConversionPreview {
  readonly confirmation: string;
  readonly removedMembers: readonly OrganizationMember[];
  readonly organizationAdminCount: number;
  readonly unusedInvitationCount: number;
}

interface OrganizationMember {
  readonly userId: string;
  readonly displayName: string;
  readonly organizationAdmin: boolean;
  readonly organizationAdminAssigned: boolean;
  readonly active: boolean;
  readonly memberships: readonly OrganizationMembership[];
}

interface OrganizationMembership {
  readonly route: MembershipRoute;
  readonly active: boolean;
  readonly verifiedAt: string | undefined;
}

type MembershipRoute = "invitation" | "github_org" | "workspace_domain";

interface GitHubInstallation {
  readonly githubOrg: GitHubOrgRef;
  readonly organizationId: string | undefined;
}

interface GitHubOrgRef {
  readonly id: string;
  readonly name: string;
}

interface LenderOrganizationPort {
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

interface Organization {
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

type OrganizationKind = "invitation" | "github_org";

type OrganizationStatus = "pending" | "approved";

interface GoogleAccounts {
  readonly mode: GoogleAccountMode;
  /** mode が workspace のときのドメイン。 */
  readonly domain: string | undefined;
}

type GoogleAccountMode = "invited_only" | "workspace";

interface OrganizationApproval {
  readonly googleAccounts: GoogleAccounts;
  readonly workspaceMembersCanCreateOrganizations: boolean;
}

type OrganizationSettingsUpdate = Partial<OrganizationApproval>;

interface GitHubUser {
  readonly avatarUrl: string;
  readonly id: string;
  readonly login: string;
  readonly name: string | undefined;
}

interface IssuedInvitation {
  readonly userId: string;
  readonly displayName: string;
  readonly token: string;
  readonly expiresAt: string;
}

interface OrganizationApplication {
  readonly name: string;
  readonly purpose: string;
  readonly googleAccounts: GoogleAccounts;
}

interface OrganizationPort {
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

interface CurrentUser {
  readonly id: string;
  readonly displayName: string;
  readonly role: ConsoleRole;
  readonly canCreateOrganization: boolean;
  readonly borrowers: readonly BorrowerOwner[];
}

type ConsoleRole = "owner" | "borrower";

interface BorrowerOwner {
  readonly id: string;
  readonly kind: "user" | "organization";
  readonly displayName: string;
  readonly organizationAdmin: boolean;
}

interface SessionApi {
  readonly getMe: () => Promise<ApiResult<CurrentUser>>;
  readonly logout: () => Promise<ApiResult<undefined>>;
}

interface RegisterSshKey {
  readonly name: string;
  readonly publicKey: string;
}

interface SshKey {
  readonly id: string;
  readonly name: string;
  readonly fingerprint: string;
  readonly createdAt: string;
}

interface SshKeyPort {
  readonly list: () => Promise<ApiResult<readonly SshKey[]>>;
  readonly register: (input: RegisterSshKey) => Promise<ApiResult<SshKey>>;
  readonly remove: (id: string) => Promise<ApiResult<undefined>>;
}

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
          body: { displayName: displayName.trim() },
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
          params: { path: { organizationId, username: username.trim() } },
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
      () => requestAdminOrganizations(client),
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

const toCurrentUser = ({
  id,
  displayName,
  role,
  canCreateOrganization,
  borrowers,
}: components["schemas"]["Me"]): CurrentUser => ({
  borrowers: borrowers.map(({ id: borrowerId, displayName: name, kind, organizationAdmin }) => ({
    displayName: name,
    id: borrowerId,
    kind,
    organizationAdmin,
  })),
  canCreateOrganization,
  displayName,
  id,
  role,
});

const createSessionApi = (client: ApiClient): SessionApi => ({
  getMe: (): Promise<ApiResult<CurrentUser>> =>
    sendApiRequest(() => client.request("get", "/me"), toCurrentUser),
  logout: (): Promise<ApiResult<undefined>> =>
    sendEmptyApiRequest(() => client.request("post", "/auth/logout")),
});

const toSshKey = ({
  id,
  name,
  fingerprint,
  createdAt,
}: components["schemas"]["SSHKey"]): SshKey => ({
  createdAt,
  fingerprint,
  id,
  name,
});

const createSshKeyApi = (client: ApiClient): SshKeyPort => ({
  list: (): Promise<ApiResult<readonly SshKey[]>> =>
    sendApiRequest(
      () => client.request("get", "/ssh-keys"),
      ({ items }) => items.map(toSshKey),
    ),
  register: ({ name, publicKey }: RegisterSshKey): Promise<ApiResult<SshKey>> =>
    sendApiRequest(
      () => client.request("post", "/ssh-keys", { body: { name, publicKey } }),
      toSshKey,
    ),
  remove: (sshKeyId: string): Promise<ApiResult<undefined>> =>
    sendEmptyApiRequest(() =>
      client.request("delete", "/ssh-keys/{sshKeyId}", { params: { path: { sshKeyId } } }),
    ),
});

const sshKeys = createSshKeyApi(browserApiClient);

interface AdminUser {
  readonly id: string;
  readonly displayName: string;
}

const adminUsersKey = ["identity", "admin", "users"] as const;
const adminUsersOptions = (): ApiQueryOptions<readonly AdminUser[]> =>
  apiQueryOptions(adminUsersKey, () =>
    sendApiRequest(
      () => browserApiClient.request("get", "/admin/users"),
      ({ items }) => items.map(({ id, displayName }) => ({ id, displayName })),
    ),
  );

const requestAdminOrganizations = (
  client: ApiClient,
): Promise<
  ApiResponse<paths["/admin/organizations"]["get"]["responses"][200]["content"]["application/json"]>
> => client.request("get", "/admin/organizations");

const sessionKey = ["identity", "me"] as const;
const identityKey = ["identity"] as const;
const adminOrganizationsKey = ["identity", "admin", "organizations"] as const;
const installationsKey = ["identity", "admin", "github-installations"] as const;
const sshKeysKey = (viewerId: string | undefined): QueryKey => {
  if (viewerId === undefined) {
    return ["identity", "signed-out", "ssh-keys"];
  }
  return ownerQueryKey("identity", { id: viewerId, kind: "user" }, "ssh-keys");
};
const organizationsKey = (viewerId: string): QueryKey =>
  ownerQueryKey("identity", { id: viewerId, kind: "user" }, "organizations");
const membersKey = (organizationId: string): QueryKey =>
  ownerQueryKey("identity", { id: organizationId, kind: "organization" }, "members");
const organizationApi = createOrganizationApi(browserApiClient);
const adminOrganizationApi = createLenderOrganizationApi(browserApiClient);
const sessionApi = createSessionApi(browserApiClient);

const sessionOptions = (): ApiQueryOptions<CurrentUser> =>
  apiQueryOptions(sessionKey, () => sessionApi.getMe());

const sshKeysOptions = (viewerId: string | undefined): ApiQueryOptions<readonly SshKey[]> =>
  apiQueryOptions(sshKeysKey(viewerId), () => sshKeys.list());

const organizationsOptions = (viewerId: string): ApiQueryOptions<readonly Organization[]> =>
  apiQueryOptions(organizationsKey(viewerId), () => organizationApi.list());

const membersOptions = (id: string): ApiQueryOptions<readonly OrganizationMember[]> =>
  apiQueryOptions(membersKey(id), () => organizationApi.listMembers(id));

const adminOrganizationsOptions = (): ApiQueryOptions<readonly Organization[]> =>
  apiQueryOptions(adminOrganizationsKey, () => adminOrganizationApi.list());

const installationsOptions = (): ApiQueryOptions<readonly GitHubInstallation[]> =>
  apiQueryOptions(installationsKey, () => adminOrganizationApi.listInstallations());

const conversionPreviewOptions = (id: string): ApiQueryOptions<GitHubConversionPreview> =>
  apiQueryOptions([...adminOrganizationsKey, id, "github-conversion"], () =>
    adminOrganizationApi.previewConversion(id),
  );

const identityKeys = {
  all: identityKey,
  session: sessionKey,
  adminUsers: adminUsersKey,
  adminOrganizations: adminOrganizationsKey,
  installations: installationsKey,
  sshKeys: sshKeysKey,
  organizations: organizationsKey,
  members: membersKey,
} as const;

export type {
  AdminUser,
  BorrowerOwner,
  ConsoleRole,
  CurrentUser,
  GitHubConversionPreview,
  GitHubInstallation,
  GitHubOrgRef,
  GitHubUser,
  GoogleAccountMode,
  GoogleAccounts,
  IssuedInvitation,
  LenderOrganizationPort,
  MembershipRoute,
  Organization,
  OrganizationApplication,
  OrganizationApproval,
  OrganizationKind,
  OrganizationMember,
  OrganizationMembership,
  OrganizationPort,
  OrganizationSettingsUpdate,
  OrganizationStatus,
  RegisterSshKey,
  SessionApi,
  SshKey,
  SshKeyPort,
};

export {
  adminOrganizationsOptions,
  adminUsersOptions,
  conversionPreviewOptions,
  createLenderOrganizationApi,
  createOrganizationApi,
  createSessionApi,
  createSshKeyApi,
  identityKeys,
  installationsOptions,
  membersOptions,
  organizationApi,
  organizationsOptions,
  sessionApi,
  sessionOptions,
  sshKeys,
  sshKeysOptions,
};
