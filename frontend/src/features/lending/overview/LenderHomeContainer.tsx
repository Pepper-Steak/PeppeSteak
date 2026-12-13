import type { ReactElement } from "react";
import { useNow } from "../../../components/ui/DateTime/useNow.ts";
import { ApiErrorRedirect } from "../../../shell/errors/ApiErrorRedirect.tsx";
import { type HostCapacity, nearestDeadlines } from "../lenderOverview.ts";
import { actionsState, listState, requiresRedirect } from "../lenderOverviewState.ts";
import {
  useLenderActions,
  useLenderDeadlines,
  useLenderHostCapacity,
} from "../useLenderOverview.ts";
import { LenderHomePresentational } from "./LenderHomePresentational.tsx";

// 要対応と期限は上位 3 件。提供ホストは、状態の悪いホストを落とさないよう全件を出す。
const overviewLimit = 3;
const allHosts = (items: readonly HostCapacity[]): readonly HostCapacity[] => items;

const LenderHomeContainer = (): ReactElement => {
  const actions = useLenderActions();
  const deadlines = useLenderDeadlines();
  const hosts = useLenderHostCapacity();
  const now = useNow();
  const redirect = [actions.error, deadlines.error, hosts.error].find(requiresRedirect);
  if (redirect !== undefined) {
    return <ApiErrorRedirect failure={redirect.failure} />;
  }
  const deadlineState = listState(deadlines, (items) =>
    nearestDeadlines(items)
      .slice(0, overviewLimit)
      .map(({ borrower, expiresAt, id, status }) => ({
        borrower,
        expiresAt: new Date(expiresAt),
        id,
        status,
      })),
  );
  return (
    <LenderHomePresentational
      actions={actionsState(actions, overviewLimit)}
      deadlines={deadlineState}
      hosts={listState({ ...hosts, error: hosts.error ?? undefined }, allHosts)}
      now={now}
    />
  );
};

export { LenderHomeContainer };
