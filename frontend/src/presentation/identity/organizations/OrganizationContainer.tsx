import { type ReactElement, useState } from "react";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type { CurrentUser } from "../../../application/identity/session.ts";
import { useConsoleScope } from "../../app/consoleScope.ts";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { useMe } from "../useMe.ts";
import { OrganizationPresentational } from "./OrganizationPresentational.tsx";
import type { WithdrawalState } from "./organizationTypes.ts";
import { selectionFor, toOrganizationView } from "./toOrganizationView.ts";
import { useApplicationForm } from "./useApplicationForm.ts";
import { useMemberManagement } from "./useMemberManagement.ts";
import { useGitHubTool, useInviteTool } from "./useMemberTools.ts";
import {
  useMyOrganizations,
  useOrganizationMembers,
  useWithdrawApplication,
} from "./useOrganizationQueries.ts";

const useWithdrawal = (organizationId: string | undefined): WithdrawalState => {
  const withdraw = useWithdrawApplication();
  const [confirming, setConfirming] = useState<boolean>(false);
  const onConfirm = (): void => {
    if (organizationId !== undefined) {
      withdraw.mutate(organizationId, { onSuccess: () => setConfirming(false) });
    }
  };
  const onWithdraw = (): void => {
    withdraw.reset();
    setConfirming(true);
  };
  const onCancel = (): void => setConfirming(false);
  return {
    busy: withdraw.isPending,
    confirming,
    error: withdraw.error?.message,
    onCancel,
    onConfirm,
    onWithdraw,
  };
};

interface UserOrganizationProps {
  readonly me: CurrentUser;
  readonly owner: BorrowerOwner | undefined;
  readonly ownerLabel: string | undefined;
  readonly now: Date;
}

const OrganizationForUser = ({
  me,
  owner,
  ownerLabel,
  now,
}: UserOrganizationProps): ReactElement => {
  const list = useMyOrganizations(me.id);
  const selection = selectionFor(list, me, owner);
  let activeId: string | undefined;
  let pendingId: string | undefined;
  if (selection.mode === "active") {
    activeId = selection.organization.id;
  }
  if (selection.mode === "pending") {
    pendingId = selection.organization.id;
  }
  const parts = {
    form: useApplicationForm(me.id, selection.mode === "none" && me.canCreateOrganization),
    github: useGitHubTool(activeId ?? ""),
    invite: useInviteTool(activeId ?? "", globalThis.location.origin),
    list,
    management: useMemberManagement(activeId ?? ""),
    me,
    members: useOrganizationMembers(activeId),
    withdrawal: useWithdrawal(pendingId),
  };
  return (
    <OrganizationPresentational
      now={now}
      ownerLabel={ownerLabel}
      view={toOrganizationView(selection, parts)}
    />
  );
};

const OrganizationContainer = (): ReactElement => {
  const me = useMe();
  const { owner, ownerLabel } = useConsoleScope();
  const now = useNow();
  if (me.data === undefined) {
    return (
      <OrganizationPresentational now={now} ownerLabel={ownerLabel} view={{ org: "loading" }} />
    );
  }
  return <OrganizationForUser me={me.data} now={now} owner={owner} ownerLabel={ownerLabel} />;
};

export { OrganizationContainer };
