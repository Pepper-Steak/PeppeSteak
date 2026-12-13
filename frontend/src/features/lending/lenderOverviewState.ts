import type { UseQueryResult } from "@tanstack/react-query";
import { ApiQueryError } from "../../api/apiErrors.ts";
import { apiErrorRoute } from "../../shell/errors/apiErrorRoute.ts";
import type { LenderAction } from "../operation/public.ts";
import { prioritizeActions } from "../operation/public.ts";
import type { ActionState, OverviewState } from "./overviewViewModel.ts";
import type { LendingRead } from "./useNamedLendings.ts";

type Actions = readonly LenderAction[];

const destinations = {
  borrowers: { label: "借り手へ", to: "/lender/borrowers" },
  history: { label: "処理履歴へ", to: "/lender/operations" },
  hosts: { label: "提供ホストへ", to: "/lender/hosts" },
  none: undefined,
  organizations: { label: "組織へ", to: "/lender/organizations" },
} as const;

const requiresRedirect = (error: Error | null | undefined): error is ApiQueryError =>
  error instanceof ApiQueryError && apiErrorRoute(error.failure, "/") !== undefined;

const listState = <T, U>(
  query: LendingRead<readonly T[]>,
  map: (entries: readonly T[]) => readonly U[],
): OverviewState<U> => {
  if (query.error !== undefined) {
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
  const state = listState({ ...query, error: query.error ?? undefined }, (rows) =>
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
