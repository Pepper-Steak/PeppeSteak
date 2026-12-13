import {
  type QueryClient,
  type UseMutationResult,
  type UseQueryResult,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { unwrapApiResult } from "../../../api/apiErrors.ts";
import {
  adminOrganizationsKey,
  adminOrganizationsOptions,
  conversionPreviewOptions,
  installationsKey,
  installationsOptions,
  sessionKey,
} from "../../../api/identity.ts";
import { adminLendingsKey, adminLendingsOptions } from "../../../api/lending.ts";
import type { LendingSummary, LendingTerms } from "../../lending/public.ts";
import type {
  ApprovalOutcome,
  GitHubConversionPreview,
  GitHubInstallation,
  OrganizationApproval,
  OrganizationSettingsUpdate,
} from "../lenderOrganizations.ts";
import { lenderOrganizations } from "../lenderOrganizations.ts";
import type { Organization } from "../organizations.ts";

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

const refresh = async (client: QueryClient): Promise<void> => {
  await Promise.all([
    client.invalidateQueries({ queryKey: sessionKey }),
    client.invalidateQueries({ queryKey: adminOrganizationsKey }),
    client.invalidateQueries({ queryKey: adminLendingsKey }),
    client.invalidateQueries({ queryKey: installationsKey }),
  ]);
};

const useAdminOrganizations = (): UseQueryResult<readonly Organization[]> =>
  useQuery(adminOrganizationsOptions());

const useAdminLendings = (): UseQueryResult<readonly LendingSummary[]> =>
  useQuery({
    ...adminLendingsOptions(),
    select: (lendings: readonly LendingSummary[]): readonly LendingSummary[] => lendings,
  });

const useInstallations = (): UseQueryResult<readonly GitHubInstallation[]> =>
  useQuery({
    ...installationsOptions(),
    retry: false,
  });

const useConversionPreview = (
  organizationId: string | undefined,
): UseQueryResult<GitHubConversionPreview> =>
  useQuery({
    ...conversionPreviewOptions(organizationId ?? ""),
    enabled: organizationId !== undefined,
  });

/** 承認と貸出の作成を順に送る。どちらで止まったかは結果で返し、例外にしない。 */
const useApproveAndLend = (): UseMutationResult<ApprovalOutcome, Error, ApproveInput> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ organizationId, approval, terms }: ApproveInput): Promise<ApprovalOutcome> =>
      lenderOrganizations.approveAndLend(organizationId, approval, terms),
    onSettled: (): Promise<void> => refresh(client),
  });
};

const useAttachLending = (): UseMutationResult<ApprovalOutcome, Error, LendInput> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ organizationId, terms }: LendInput): Promise<ApprovalOutcome> =>
      lenderOrganizations.attachLending(organizationId, terms),
    onSettled: (): Promise<void> => refresh(client),
  });
};

const useRejectOrganization = (): UseMutationResult<undefined, Error, string> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (organizationId: string): Promise<undefined> =>
      unwrapApiResult(await lenderOrganizations.reject(organizationId)),
    onSuccess: (): Promise<void> => refresh(client),
  });
};

const useCreateGitHubOrganization = (): UseMutationResult<Organization, Error, string> => {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (githubOrgId: string): Promise<Organization> =>
      unwrapApiResult(await lenderOrganizations.createGitHubOrganization(githubOrgId)),
    onSuccess: (): Promise<void> => refresh(client),
  });
};

const useConvertToGitHub = (): UseMutationResult<Organization, Error, ConvertInput> => {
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
