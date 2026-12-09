import {
  type QueryClient,
  type UseMutationResult,
  type UseQueryResult,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import type {
  ApprovalOutcome,
  GitHubConversionPreview,
  GitHubInstallation,
  OrganizationApproval,
  OrganizationSettingsUpdate,
} from "../../../application/identity/lenderOrganizations.ts";
import type { Organization } from "../../../application/identity/organizations.ts";
import type { LendingSummary, LendingTerms } from "../../../application/lending/lendingAdmin.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";

interface ApproveInput {
  readonly organizationId: string;
  readonly approval: OrganizationApproval;
  readonly terms: LendingTerms;
}

interface LendInput {
  readonly organizationId: string;
  readonly terms: LendingTerms;
}

interface ConvertInput {
  readonly confirmation: string;
  readonly organizationId: string;
  readonly githubOrgId: string;
}

const organizationsKey = ["identity", "admin", "organizations"] as const;
const lendingsKey = ["lending", "admin", "lendings"] as const;
const installationsKey = ["identity", "admin", "github-installations"] as const;

const refresh = async (client: QueryClient): Promise<void> => {
  await Promise.all([
    client.invalidateQueries({ queryKey: ["identity", "me"] }),
    client.invalidateQueries({ queryKey: organizationsKey }),
    client.invalidateQueries({ queryKey: lendingsKey }),
    client.invalidateQueries({ queryKey: installationsKey }),
  ]);
};

const useAdminOrganizations = (): UseQueryResult<readonly Organization[]> => {
  const { lenderOrganizations } = useApiUseCases();
  return useQuery({
    queryFn: async () => unwrapApiResult(await lenderOrganizations.list()),
    queryKey: organizationsKey,
  });
};

const useAdminLendings = (): UseQueryResult<readonly LendingSummary[]> => {
  const { lendingAdmin } = useApiUseCases();
  return useQuery({
    queryFn: async () => unwrapApiResult(await lendingAdmin.list()),
    queryKey: lendingsKey,
  });
};

const useInstallations = (): UseQueryResult<readonly GitHubInstallation[]> => {
  const { lenderOrganizations } = useApiUseCases();
  return useQuery({
    queryFn: async () => unwrapApiResult(await lenderOrganizations.listInstallations()),
    queryKey: installationsKey,
    retry: false,
  });
};

const useConversionPreview = (
  organizationId: string | undefined,
): UseQueryResult<GitHubConversionPreview> => {
  const { lenderOrganizations } = useApiUseCases();
  return useQuery({
    enabled: organizationId !== undefined,
    queryFn: async () =>
      unwrapApiResult(await lenderOrganizations.previewConversion(organizationId ?? "")),
    queryKey: [...organizationsKey, organizationId ?? "", "github-conversion"],
  });
};

/** 承認と貸出の作成を順に送る。どちらで止まったかは結果で返し、例外にしない。 */
const useApproveAndLend = (): UseMutationResult<ApprovalOutcome, Error, ApproveInput> => {
  const { lenderOrganizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ organizationId, approval, terms }: ApproveInput): Promise<ApprovalOutcome> =>
      lenderOrganizations.approveAndLend(organizationId, approval, terms),
    onSettled: (): Promise<void> => refresh(client),
  });
};

const useAttachLending = (): UseMutationResult<ApprovalOutcome, Error, LendInput> => {
  const { lenderOrganizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ organizationId, terms }: LendInput): Promise<ApprovalOutcome> =>
      lenderOrganizations.attachLending(organizationId, terms),
    onSettled: (): Promise<void> => refresh(client),
  });
};

const useRejectOrganization = (): UseMutationResult<undefined, Error, string> => {
  const { lenderOrganizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (organizationId: string): Promise<undefined> =>
      unwrapApiResult(await lenderOrganizations.reject(organizationId)),
    onSuccess: (): Promise<void> => refresh(client),
  });
};

const useCreateGitHubOrganization = (): UseMutationResult<Organization, Error, string> => {
  const { lenderOrganizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (githubOrgId: string): Promise<Organization> =>
      unwrapApiResult(await lenderOrganizations.createGitHubOrganization(githubOrgId)),
    onSuccess: (): Promise<void> => refresh(client),
  });
};

const useConvertToGitHub = (): UseMutationResult<Organization, Error, ConvertInput> => {
  const { lenderOrganizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async ({
      confirmation,
      organizationId,
      githubOrgId,
    }: ConvertInput): Promise<Organization> =>
      unwrapApiResult(
        await lenderOrganizations.convertToGitHub(organizationId, githubOrgId, confirmation),
      ),
    onSuccess: (): Promise<void> => refresh(client),
  });
};

interface SettingsInput {
  readonly organizationId: string;
  readonly settings: OrganizationSettingsUpdate;
}

const useUpdateOrganizationSettings = (): UseMutationResult<Organization, Error, SettingsInput> => {
  const { lenderOrganizations } = useApiUseCases();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async ({ organizationId, settings }: SettingsInput): Promise<Organization> =>
      unwrapApiResult(await lenderOrganizations.updateSettings(organizationId, settings)),
    onSuccess: (): Promise<void> => refresh(client),
  });
};

export {
  useAdminLendings,
  useAdminOrganizations,
  useApproveAndLend,
  useAttachLending,
  useConversionPreview,
  useConvertToGitHub,
  useCreateGitHubOrganization,
  useInstallations,
  useRejectOrganization,
  useUpdateOrganizationSettings,
};
