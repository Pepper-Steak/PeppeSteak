import type { UseQueryResult } from "@tanstack/react-query";
import type { LenderOverview } from "../../../application/lending/lenderOverview.ts";
import { prioritizeActions } from "../../../application/operation/lenderActions.ts";
import { apiErrorRoute } from "../../api/apiErrorRoute.ts";
import { ApiQueryError } from "../../api/apiErrors.ts";
import type { ActionState, OverviewState } from "./overviewViewModel.ts";

type Actions = NonNullable<
  Extract<Awaited<ReturnType<LenderOverview["listActions"]>>, { kind: "success" }>["data"]
>;

const destinations = {
  borrowers: { label: "借り手へ", to: "/lender/borrowers" },
  history: { label: "処理履歴へ", to: "/lender/operations" },
  hosts: { label: "提供ホストへ", to: "/lender/hosts" },
  none: undefined,
  organizations: { label: "組織へ", to: "/lender/organizations" },
} as const;

const requiresRedirect = (error: Error | null): error is ApiQueryError =>
  error instanceof ApiQueryError && apiErrorRoute(error.failure, "/") !== undefined;

const listState = <T, U>(
  query: UseQueryResult<readonly T[]>,
  map: (entries: readonly T[]) => readonly U[],
): OverviewState<U> => {
  if (query.isError) {
    return { onRetry: query.refetch, status: "error" };
  }
  if (query.data === undefined) {
    return { status: "loading" };
  }
  const entries = map(query.data);
  if (entries.length === 0) {
    return { status: "empty" };
  }
  return { entries, status: "ready" };
};

const actionsState = (query: UseQueryResult<Actions>, limit?: number): ActionState => {
  const state = listState(query, (rows) =>
    prioritizeActions(rows).map((row) => ({
      details: row.details,
      id: row.id,
      isAbnormal: row.isAbnormal,
      summary: row.summary,
      target: row.target,
      destination: destinations[row.area],
      detectedAt: new Date(row.detectedAt),
    })),
  );
  if (state.status !== "ready") {
    return state;
  }
  return {
    count: state.entries.length,
    entries: state.entries.slice(0, limit ?? state.entries.length),
    status: "ready",
  };
};

export { actionsState, listState, requiresRedirect };
