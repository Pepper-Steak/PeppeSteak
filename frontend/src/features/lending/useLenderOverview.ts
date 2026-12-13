import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import { hostsOptions } from "../../api/compute.ts";
import { lenderActionsOptions } from "../../api/lending.ts";
import { useMe } from "../identity/public.ts";
import type { LenderAction } from "../operation/public.ts";
import { type HostCapacity, type LendingDeadline, toDeadlines } from "./lenderOverview.ts";
import { type LendingRead, useNamedLendings } from "./useNamedLendings.ts";

const useLenderActions = (): UseQueryResult<readonly LenderAction[]> => {
  const { data: me } = useMe();
  return useQuery({ ...lenderActionsOptions(me?.id ?? ""), enabled: me?.role === "owner" });
};

const useLenderDeadlines = (): LendingRead<readonly LendingDeadline[]> => {
  const { data, error, refetch } = useNamedLendings();
  return { data: data && toDeadlines(data), error, refetch };
};

const useLenderHostCapacity = (): UseQueryResult<readonly HostCapacity[]> =>
  useQuery(hostsOptions());

export { useLenderActions, useLenderDeadlines, useLenderHostCapacity };
