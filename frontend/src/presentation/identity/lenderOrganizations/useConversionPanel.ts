import type { UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";
import type {
  GitHubConversionPreview,
  GitHubInstallation,
} from "../../../application/identity/lenderOrganizations.ts";
import type { Organization } from "../../../application/identity/organizations.ts";
import type { ConversionPanel, ListState, OutcomeNotice } from "./lenderOrganizationTypes.ts";
import { useConversionPreview, useConvertToGitHub } from "./useLenderOrganizationQueries.ts";

interface ConversionController {
  readonly panel: ConversionPanel | undefined;
  readonly open: (organization: Organization) => void;
  readonly close: () => void;
}

const previewState = (
  query: UseQueryResult<GitHubConversionPreview>,
): ListState<GitHubConversionPreview> => {
  if (query.isError) {
    const retry = (): void => {
      query.refetch().catch(() => undefined);
    };
    return { message: query.error.message, onRetry: retry, status: "error" };
  }
  if (query.isFetching || query.data === undefined) {
    return { status: "loading" };
  }
  return { items: [query.data], status: "ready" };
};

const unlinked = (installations: readonly GitHubInstallation[]): readonly GitHubInstallation[] =>
  installations.filter(({ organizationId }) => organizationId === undefined);

interface PanelInput {
  readonly organization: Organization;
  readonly installations: readonly GitHubInstallation[];
  readonly chosen: string;
  readonly preview: UseQueryResult<GitHubConversionPreview>;
  readonly convert: ReturnType<typeof useConvertToGitHub>;
  readonly notify: (outcome: OutcomeNotice) => void;
  readonly close: () => void;
}

const toPanel = (input: PanelInput): Omit<ConversionPanel, "onSelect"> => {
  const { organization, convert, notify, close } = input;
  const choices = unlinked(input.installations);
  const chosen = choices.find(({ githubOrg }) => githubOrg.id === input.chosen);
  const selectedOrgId = chosen?.githubOrg.id ?? choices[0]?.githubOrg.id ?? "";
  const onConfirm = (): void => {
    const confirmation = input.preview.data?.confirmation;
    if (input.preview.isFetching || confirmation === undefined || selectedOrgId === "") {
      return;
    }
    const onSuccess = (): void => {
      notify({ kind: "converted", name: organization.name });
      close();
    };
    const onError = (): void => {
      input.preview.refetch().catch(() => undefined);
    };
    convert.mutate(
      { confirmation, githubOrgId: selectedOrgId, organizationId: organization.id },
      { onError, onSuccess },
    );
  };
  return {
    choices,
    converting: convert.isPending,
    error: convert.error?.message,
    kind: "convert",
    onClose: close,
    onConfirm,
    organization,
    preview: previewState(input.preview),
    selectedOrgId,
  };
};

/** 招待制の組織を GitHub の Org 連携に切り替える前に、外れる人を確かめる（D-80）。 */
const useConversionPanel = (
  installations: readonly GitHubInstallation[],
  notify: (outcome: OutcomeNotice) => void,
): ConversionController => {
  const [organization, setOrganization] = useState<Organization | undefined>(undefined);
  const [chosen, setChosen] = useState<string>("");
  const preview = useConversionPreview(organization?.id);
  const convert = useConvertToGitHub();
  const close = (): void => setOrganization(undefined);
  const open = (target: Organization): void => {
    convert.reset();
    notify({ kind: "none" });
    setChosen("");
    setOrganization(target);
  };
  if (organization === undefined) {
    return { close, open, panel: undefined };
  }
  const panel = toPanel({ chosen, close, convert, installations, notify, organization, preview });
  return { close, open, panel: { ...panel, onSelect: setChosen } };
};

export { useConversionPanel };
