import { type QueryKey, type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type {
  ConsoleLending,
  NoConsoleLending,
} from "../../../application/lending/consoleReads.ts";
import type { ComputeInstance } from "../../../domain/compute/instance.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useConsoleScope } from "../../app/consoleScope.ts";
import { ownerQueryKey } from "../../query/queryKeys.ts";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { InstanceListPresentational } from "./InstanceListPresentational.tsx";

const refreshIntervalMs = 3000;
type RefreshSchedule = typeof refreshIntervalMs | false;
type FailureMessage =
  | "VM の一覧を取得できませんでした。"
  | "貸出の上限を取得できませんでした。"
  | undefined;
const noOwnerInstancesKey: QueryKey = ["compute", "no-owner", "instances"];
const noOwnerLendingKey: QueryKey = ["lending", "no-owner"];

interface QuerySnapshot<Data> {
  readonly state: { readonly data: Data | undefined };
}

const getOwnerId = (owner: BorrowerOwner | undefined): string => {
  if (owner === undefined) {
    throw new Error("表示できる持ち主がありません。");
  }
  return owner.id;
};

const instancesQueryKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerInstancesKey;
  }
  return ownerQueryKey("compute", owner, "instances");
};

const lendingQueryKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerLendingKey;
  }
  return ownerQueryKey("lending", owner, "home");
};

const refreshWhileOperationsRun = ({
  state,
}: QuerySnapshot<readonly ComputeInstance[]>): RefreshSchedule => {
  const hasActiveOperation =
    state.data?.some((instance: ComputeInstance) => instance.activeOperationId !== undefined) ===
    true;
  if (hasActiveOperation) {
    return refreshIntervalMs;
  }
  return false;
};

const useInstanceListReads = (
  owner: BorrowerOwner | undefined,
): {
  readonly instances: UseQueryResult<readonly ComputeInstance[], Error>;
  readonly lending: UseQueryResult<ConsoleLending | NoConsoleLending, Error>;
} => {
  const { compute, consoleReads } = useApiUseCases();
  const instances = useQuery<readonly ComputeInstance[]>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<readonly ComputeInstance[]> =>
      unwrapApiResult(await compute.listInstances(getOwnerId(owner))),
    queryKey: instancesQueryKey(owner),
    refetchInterval: refreshWhileOperationsRun,
  });
  const lending = useQuery<ConsoleLending | NoConsoleLending>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<ConsoleLending | NoConsoleLending> =>
      unwrapApiResult(await consoleReads.getLending(getOwnerId(owner))),
    queryKey: lendingQueryKey(owner),
  });
  return { instances, lending };
};

const refetchReads = async (
  instances: UseQueryResult<readonly ComputeInstance[], Error>,
  lending: UseQueryResult<ConsoleLending | NoConsoleLending, Error>,
): Promise<void> => {
  await Promise.all([instances.refetch(), lending.refetch()]);
};

const failureMessage = (hasInstanceError: boolean, hasLendingError: boolean): FailureMessage => {
  if (hasInstanceError) {
    return "VM の一覧を取得できませんでした。";
  }
  if (hasLendingError) {
    return "貸出の上限を取得できませんでした。";
  }
  return undefined;
};

type InstanceListReads = ReturnType<typeof useInstanceListReads>;

const renderList = (
  owner: BorrowerOwner | undefined,
  ownerLabel: string | undefined,
  reads: InstanceListReads,
  now: Date,
): ReactElement => {
  const onRetry = async (): Promise<void> => refetchReads(reads.instances, reads.lending);
  if (owner === undefined) {
    return <InstanceListPresentational ownerLabel={ownerLabel} state="no-owner" />;
  }
  const message = failureMessage(reads.instances.isError, reads.lending.isError);
  if (message !== undefined) {
    return (
      <InstanceListPresentational
        message={message}
        onRetry={onRetry}
        ownerLabel={ownerLabel}
        state="error"
      />
    );
  }
  if (reads.instances.data === undefined || reads.lending.data === undefined) {
    return <InstanceListPresentational ownerLabel={ownerLabel} state="loading" />;
  }
  return (
    <InstanceListPresentational
      instances={reads.instances.data}
      lending={reads.lending.data}
      now={now}
      onRetry={onRetry}
      ownerLabel={ownerLabel}
      state="ready"
    />
  );
};

export const InstanceListContainer = (): ReactElement => {
  const { owner, ownerLabel } = useConsoleScope();
  const reads = useInstanceListReads(owner);
  const now = useNow();
  return renderList(owner, ownerLabel, reads, now);
};
