import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import type { ComputeInstance } from "../../../api/compute.ts";
import { instancesOptions } from "../../../api/compute.ts";
import { lendingOptions } from "../../../api/lending.ts";
import { useNow } from "../../../components/ui/DateTime/useNow.ts";
import { ApiReadFeedback } from "../../../shell/errors/ApiReadFeedback.tsx";
import { useOwnedConsoleScope } from "../../../shell/layouts/consoleScope.ts";
import type { BorrowerOwner } from "../../identity/public.ts";
import type { Lending } from "../../lending/public.ts";
import { InstanceListPresentational } from "./InstanceListPresentational.tsx";

const refreshIntervalMs = 3000;
type RefreshSchedule = typeof refreshIntervalMs | false;
type FailureMessage =
  | "VM の一覧を取得できませんでした。"
  | "貸出の上限を取得できませんでした。"
  | undefined;

interface QuerySnapshot<Data> {
  readonly state: { readonly data: Data | undefined };
}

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
  owner: BorrowerOwner,
): {
  readonly instances: UseQueryResult<readonly ComputeInstance[], Error>;
  readonly lending: UseQueryResult<Lending, Error>;
} => {
  const instances = useQuery<readonly ComputeInstance[]>({
    ...instancesOptions(owner),
    refetchInterval: refreshWhileOperationsRun,
  });
  const lending = useQuery<Lending>({
    ...lendingOptions(owner),
  });
  return { instances, lending };
};

const refetchReads = async (
  instances: UseQueryResult<readonly ComputeInstance[], Error>,
  lending: UseQueryResult<Lending, Error>,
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
  ownerLabel: string | undefined,
  reads: InstanceListReads,
  now: Date,
): ReactElement => {
  const onRetry = async (): Promise<void> => refetchReads(reads.instances, reads.lending);

  const message = failureMessage(reads.instances.isError, reads.lending.isError);
  if (message !== undefined) {
    return (
      <InstanceListPresentational
        feedback={
          <ApiReadFeedback
            errors={[reads.instances.error, reads.lending.error]}
            title={message}
            onRetry={onRetry}
          />
        }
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
  const { owner, ownerLabel } = useOwnedConsoleScope();
  const reads = useInstanceListReads(owner);
  const now = useNow();
  return renderList(ownerLabel, reads, now);
};
