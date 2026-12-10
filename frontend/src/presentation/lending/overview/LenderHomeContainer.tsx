import type { ReactElement } from "react";
import {
  type HostCapacity,
  nearestDeadlines,
} from "../../../application/lending/lenderOverview.ts";
import { ApiErrorRedirect } from "../../api/ApiErrorRedirect.tsx";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { LenderHomePresentational } from "./LenderHomePresentational.tsx";
import { actionsState, listState, requiresRedirect } from "./lenderOverviewState.ts";
import {
  useLenderActions,
  useLenderDeadlines,
  useLenderHostCapacity,
} from "./useLenderOverview.ts";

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
      hosts={listState(hosts, allHosts)}
      now={now}
    />
  );
};

export { LenderHomeContainer };
