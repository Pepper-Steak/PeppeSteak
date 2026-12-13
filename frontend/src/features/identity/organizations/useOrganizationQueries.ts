import {
  type QueryClient,
  type UseMutationResult,
  type UseQueryResult,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { unwrapApiResult } from "../../../api/apiErrors.ts";
import type {
  GitHubUser,
  IssuedOrganizationInvitation,
  Organization,
  OrganizationApplication,
  OrganizationMember,
} from "../../../api/identity.ts";
import {
  identityKeys,
  membersOptions,
  organizationApi,
  organizationsOptions,
} from "../../../api/identity.ts";

interface AdminChange {
  readonly userId: string;
  readonly isAdmin: boolean;
}

/** 組織の変更の後は、一覧・メンバー・GET /me（持ち主と組織の管理者）を取り直す。 */
const refreshOrganizations = async (client: QueryClient): Promise<void> => {
  await client.invalidateQueries({ queryKey: identityKeys.all });
};

const useMyOrganizations = (viewerId: string): UseQueryResult<readonly Organization[]> =>
  useQuery(organizationsOptions(viewerId));

const useOrganizationMembers = (
  organizationId: string | undefined,
): UseQueryResult<readonly OrganizationMember[]> =>
  useQuery({
    ...membersOptions(organizationId ?? ""),
    enabled: organizationId !== undefined,
  });

const useApplyOrganization = (): UseMutationResult<
  Organization,
  Error,
  OrganizationApplication
> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (application: OrganizationApplication): Promise<Organization> =>
      unwrapApiResult(await organizationApi.apply(application)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

const useWithdrawApplication = (): UseMutationResult<undefined, Error, string> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (organizationId: string): Promise<undefined> =>
      unwrapApiResult(await organizationApi.withdraw(organizationId)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

const useSetAdmin = (
  organizationId: string,
): UseMutationResult<OrganizationMember, Error, AdminChange> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async ({ userId, isAdmin }: AdminChange): Promise<OrganizationMember> =>
      unwrapApiResult(await organizationApi.setAdmin(organizationId, userId, isAdmin)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

const useRemoveMember = (organizationId: string): UseMutationResult<undefined, Error, string> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (userId: string): Promise<undefined> =>
      unwrapApiResult(await organizationApi.removeMember(organizationId, userId)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

const useIssueInvitation = (
  organizationId: string,
): UseMutationResult<IssuedOrganizationInvitation, Error, string> =>
  useMutation({
    mutationFn: async (displayName: string): Promise<IssuedOrganizationInvitation> =>
      unwrapApiResult(await organizationApi.invite(organizationId, displayName)),
  });

const useLookupGitHubUser = (
  organizationId: string,
): UseMutationResult<GitHubUser, Error, string> =>
  useMutation({
    mutationFn: async (username: string): Promise<GitHubUser> =>
      unwrapApiResult(await organizationApi.lookupGitHubUser(organizationId, username)),
  });

const useAddGitHubMember = (
  organizationId: string,
): UseMutationResult<OrganizationMember, Error, string> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (githubUserId: string): Promise<OrganizationMember> =>
      unwrapApiResult(await organizationApi.addGitHubMember(organizationId, githubUserId)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

export type { AdminChange };
export {
  useAddGitHubMember,
  useApplyOrganization,
  useIssueInvitation,
  useLookupGitHubUser,
  useMyOrganizations,
  useOrganizationMembers,
  useRemoveMember,
  useSetAdmin,
  useWithdrawApplication,
};
