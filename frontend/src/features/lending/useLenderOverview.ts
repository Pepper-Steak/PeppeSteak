import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import { hostsOptions } from "../../api/compute.ts";
import { lenderActionsOptions, toDeadlines } from "../../api/lending.ts";
import { useMe } from "../identity/public.ts";
import type { LenderAction } from "../operation/public.ts";
import type { HostCapacity, LendingDeadline } from "./lenderOverview.ts";
import { useNamedLendings } from "./useNamedLendings.ts";

const useLenderActions = (): UseQueryResult<readonly LenderAction[]> => {
  const { data: me } = useMe();
  return useQuery({ ...lenderActionsOptions(me?.id ?? ""), enabled: me?.role === "owner" });
};

const useLenderDeadlines = (): UseQueryResult<readonly LendingDeadline[]> =>
  useNamedLendings(toDeadlines);

const useLenderHostCapacity = (): UseQueryResult<readonly HostCapacity[]> =>
  useQuery(hostsOptions());

export { useLenderActions, useLenderDeadlines, useLenderHostCapacity };
