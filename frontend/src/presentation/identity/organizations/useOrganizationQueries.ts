import {
  type QueryClient,
  type UseMutationResult,
  type UseQueryResult,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import type {
  GitHubUser,
  IssuedInvitation,
  Organization,
  OrganizationApplication,
  OrganizationMember,
} from "../../../application/identity/organizations.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { ownerQueryKey } from "../../query/queryKeys.ts";

interface AdminChange {
  readonly userId: string;
  readonly isAdmin: boolean;
}

const sessionKey = ["identity", "me"] as const;

const organizationsKey = (viewerId: string): ReturnType<typeof ownerQueryKey> =>
  ownerQueryKey("identity", { id: viewerId, kind: "user" }, "organizations");

const membersKey = (organizationId: string): ReturnType<typeof ownerQueryKey> =>
  ownerQueryKey("identity", { id: organizationId, kind: "organization" }, "members");

/** 組織の変更の後は、一覧・メンバー・GET /me（持ち主と組織の管理者）を取り直す。 */
const refreshOrganizations = async (client: QueryClient): Promise<void> => {
  await client.invalidateQueries({ queryKey: ["identity"] });
};

const useMyOrganizations = (viewerId: string): UseQueryResult<readonly Organization[]> => {
  const { organizations } = useApiUseCases();
  return useQuery({
    queryFn: async () => unwrapApiResult(await organizations.list()),
    queryKey: organizationsKey(viewerId),
  });
};

const useOrganizationMembers = (
  organizationId: string | undefined,
): UseQueryResult<readonly OrganizationMember[]> => {
  const { organizations } = useApiUseCases();
  return useQuery({
    enabled: organizationId !== undefined,
    queryFn: async () => unwrapApiResult(await organizations.listMembers(organizationId ?? "")),
    queryKey: membersKey(organizationId ?? ""),
  });
};

const useApplyOrganization = (): UseMutationResult<
  Organization,
  Error,
  OrganizationApplication
> => {
  const { organizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (application: OrganizationApplication): Promise<Organization> =>
      unwrapApiResult(await organizations.apply(application)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

const useWithdrawApplication = (): UseMutationResult<undefined, Error, string> => {
  const { organizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (organizationId: string): Promise<undefined> =>
      unwrapApiResult(await organizations.withdraw(organizationId)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

const useSetAdmin = (
  organizationId: string,
): UseMutationResult<OrganizationMember, Error, AdminChange> => {
  const { organizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async ({ userId, isAdmin }: AdminChange): Promise<OrganizationMember> =>
      unwrapApiResult(await organizations.setAdmin(organizationId, userId, isAdmin)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

const useRemoveMember = (organizationId: string): UseMutationResult<undefined, Error, string> => {
  const { organizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (userId: string): Promise<undefined> =>
      unwrapApiResult(await organizations.removeMember(organizationId, userId)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

const useIssueInvitation = (
  organizationId: string,
): UseMutationResult<IssuedInvitation, Error, string> => {
  const { organizations } = useApiUseCases();
  return useMutation({
    mutationFn: async (displayName: string): Promise<IssuedInvitation> =>
      unwrapApiResult(await organizations.invite(organizationId, displayName)),
  });
};

const useLookupGitHubUser = (
  organizationId: string,
): UseMutationResult<GitHubUser, Error, string> => {
  const { organizations } = useApiUseCases();
  return useMutation({
    mutationFn: async (username: string): Promise<GitHubUser> =>
      unwrapApiResult(await organizations.lookupGitHubUser(organizationId, username)),
  });
};

const useAddGitHubMember = (
  organizationId: string,
): UseMutationResult<OrganizationMember, Error, string> => {
  const { organizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (githubUserId: string): Promise<OrganizationMember> =>
      unwrapApiResult(await organizations.addGitHubMember(organizationId, githubUserId)),
    onSuccess: (): Promise<void> => refreshOrganizations(client),
  });
};

export type { AdminChange };
export {
  membersKey,
  sessionKey,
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
