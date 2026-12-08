import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { HostCapacity, LendingDeadline } from "../../../application/lending/lenderOverview.ts";
import type { LenderAction } from "../../../application/operation/lenderActions.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";

const useLenderActions = (): UseQueryResult<readonly LenderAction[]> => {
  const { lenderOverview } = useApiUseCases();
  return useQuery({
    queryFn: async (): Promise<readonly LenderAction[]> =>
      unwrapApiResult(await lenderOverview.listActions()),
    queryKey: ["lending", "lender-overview", "actions"],
  });
};

const useLenderDeadlines = (): UseQueryResult<readonly LendingDeadline[]> => {
  const { lenderOverview } = useApiUseCases();
  return useQuery({
    queryFn: async (): Promise<readonly LendingDeadline[]> =>
      unwrapApiResult(await lenderOverview.listDeadlines()),
    queryKey: ["lending", "lender-overview", "deadlines"],
  });
};

const useLenderHostCapacity = (): UseQueryResult<readonly HostCapacity[]> => {
  const { lenderOverview } = useApiUseCases();
  return useQuery({
    queryFn: async (): Promise<readonly HostCapacity[]> =>
      unwrapApiResult(await lenderOverview.listCapacity()),
    queryKey: ["lending", "lender-overview", "capacity"],
  });
};

export { useLenderActions, useLenderDeadlines, useLenderHostCapacity };
