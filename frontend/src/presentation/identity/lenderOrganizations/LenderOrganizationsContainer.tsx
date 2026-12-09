import type { UseQueryResult } from "@tanstack/react-query";
import { type ReactElement, useState } from "react";
import type { Organization } from "../../../application/identity/organizations.ts";
import {
  type LendingSummary,
  organizationLendingStatuses,
} from "../../../application/lending/lendingAdmin.ts";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { LenderOrganizationsPresentational } from "./LenderOrganizationsPresentational.tsx";
import type {
  InstallationsState,
  LenderPanel,
  ListState,
  OrganizationRow,
  OutcomeNotice,
} from "./lenderOrganizationTypes.ts";
import { itemsOf } from "./listHelpers.ts";
import { useConversionPanel } from "./useConversionPanel.ts";
import {
  useAdminLendings,
  useAdminOrganizations,
  useCreateGitHubOrganization,
  useInstallations,
} from "./useLenderOrganizationQueries.ts";
import { useTermsPanel } from "./useTermsPanel.ts";

const toListState = <U,>(
  queries: readonly UseQueryResult<unknown>[],
  items: () => readonly U[] | undefined,
): ListState<U> => {
  const failed = queries.find((query) => query.isError);
  if (failed !== undefined) {
    const retry = (): void => {
      for (const query of queries) {
        query.refetch().catch(() => undefined);
      }
    };
    return { message: failed.error?.message ?? "", onRetry: retry, status: "error" };
  }
  const ready = items();
  if (ready === undefined) {
    return { status: "loading" };
  }
  return { items: ready, status: "ready" };
};

const useInstallationsState = (notify: (outcome: OutcomeNotice) => void): InstallationsState => {
  const installations = useInstallations();
  const create = useCreateGitHubOrganization();
  const onCreate = (githubOrgId: string): void => {
    notify({ kind: "none" });
    create.mutate(githubOrgId, {
      onSuccess: (organization: Organization): void =>
        notify({ kind: "created", name: organization.name }),
    });
  };
  let creatingOrgId: string | undefined;
  if (create.isPending) {
    creatingOrgId = create.variables;
  }
  return {
    creatingOrgId,
    error: create.error?.message,
    list: toListState([installations], () => installations.data),
    onCreate,
  };
};

const organizationRows = (
  organizations: readonly Organization[] | undefined,
  lendings: readonly LendingSummary[] | undefined,
): readonly OrganizationRow[] | undefined => {
  if (organizations === undefined || lendings === undefined) {
    return undefined;
  }
  const lent = organizationLendingStatuses(lendings);
  return organizations
    .filter(({ status }) => status === "approved")
    .map((organization) => ({ lendingStatus: lent.get(organization.id), organization }));
};

interface PanelControls {
  readonly onConvert: (organization: Organization) => void;
  readonly onSettings: (organization: Organization) => void;
  readonly onLend: (organization: Organization) => void;
  readonly onReview: (organization: Organization) => void;
}

const panelControls = (
  terms: ReturnType<typeof useTermsPanel>,
  conversion: ReturnType<typeof useConversionPanel>,
): PanelControls => ({
  onConvert: (organization: Organization): void => {
    terms.close();
    conversion.open(organization);
  },
  onSettings: (organization: Organization): void => {
    conversion.close();
    terms.open("settings", organization);
  },
  onLend: (organization: Organization): void => {
    conversion.close();
    terms.open("lend", organization);
  },
  onReview: (organization: Organization): void => {
    conversion.close();
    terms.open("approve", organization);
  },
});

const LenderOrganizationsContainer = (): ReactElement => {
  const now = useNow();
  const [outcome, setOutcome] = useState<OutcomeNotice>({ kind: "none" });
  const organizations = useAdminOrganizations();
  const lendings = useAdminLendings();
  const installations = useInstallationsState(setOutcome);
  const terms = useTermsPanel(now, setOutcome);
  const conversion = useConversionPanel(itemsOf(installations.list), setOutcome);
  const controls = panelControls(terms, conversion);
  const panel: LenderPanel = terms.panel ?? conversion.panel ?? { kind: "none" };
  return (
    <LenderOrganizationsPresentational
      applications={toListState([organizations], () =>
        organizations.data?.filter(({ status }) => status === "pending"),
      )}
      installations={installations}
      now={now}
      onConvert={controls.onConvert}
      onLend={controls.onLend}
      onReview={controls.onReview}
      onSettings={controls.onSettings}
      organizations={toListState([organizations, lendings], () =>
        organizationRows(organizations.data, lendings.data),
      )}
      outcome={outcome}
      panel={panel}
    />
  );
};

export { LenderOrganizationsContainer };
