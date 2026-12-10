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

const overviewLimit = 3;
const takeHosts = (items: readonly HostCapacity[]): readonly HostCapacity[] =>
  items.slice(0, overviewLimit);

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
      .map((item) => Object.assign(item, { expiresAt: new Date(item.expiresAt) })),
  );
  return (
    <LenderHomePresentational
      actions={actionsState(actions, overviewLimit)}
      deadlines={deadlineState}
      hosts={listState(hosts, takeHosts)}
      now={now}
    />
  );
};

export { LenderHomeContainer };
