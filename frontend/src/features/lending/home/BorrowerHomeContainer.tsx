import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import { useLocation } from "react-router";
import { instancesOptions } from "../../../api/compute.ts";
import { sshKeysOptions } from "../../../api/identity.ts";
import type { Lending } from "../../../api/lending.ts";
import { lendingOptions } from "../../../api/lending.ts";
import { operationsOptions } from "../../../api/operation.ts";
import { useNow } from "../../../components/ui/DateTime/useNow.ts";
import { ApiReadFeedback } from "../../../shell/errors/ApiReadFeedback.tsx";
import { useOwnedConsoleScope } from "../../../shell/layouts/consoleScope.ts";
import type { ComputeInstance } from "../../compute/public.ts";
import type { CurrentUser, SshKey } from "../../identity/public.ts";
import { type BorrowerOwner, useMe } from "../../identity/public.ts";
import type { Operation } from "../../operation/public.ts";
import { BorrowerHomePresentational } from "./BorrowerHomePresentational.tsx";
import { borrowerHomeExpiry } from "./borrowerHomeExpiry.ts";
import { borrowerHomeNextAction } from "./borrowerHomeNextAction.ts";

const refreshIntervalMs = 3000;
type RefreshSchedule = typeof refreshIntervalMs | false;

type DoneKind = "none" | "created" | "published" | "failed";

interface QuerySnapshot<Data> {
  readonly state: { readonly data: Data | undefined };
}

interface HomeReads {
  readonly lending: UseQueryResult<Lending, Error>;
  readonly instances: UseQueryResult<readonly ComputeInstance[], Error>;
  readonly operations: UseQueryResult<readonly Operation[], Error>;
  readonly keys: UseQueryResult<readonly SshKey[], Error>;
}

interface HomeData {
  readonly lending: Lending;
  readonly instances: readonly ComputeInstance[];
  readonly operations: readonly Operation[];
  readonly keys: readonly SshKey[];
}

const hasActiveInstanceOperation = ({
  state,
}: QuerySnapshot<readonly ComputeInstance[]>): boolean =>
  state.data?.some((instance: ComputeInstance) => instance.activeOperationId !== undefined) ===
  true;

const hasRunningOperation = ({ state }: QuerySnapshot<readonly Operation[]>): boolean =>
  state.data?.some(
    (operation: Operation) => operation.status === "pending" || operation.status === "running",
  ) === true;

const refreshWhenActive = (hasActive: boolean): RefreshSchedule => {
  if (hasActive) {
    return refreshIntervalMs;
  }
  return false;
};

const useHomeReads = (owner: BorrowerOwner, userId: string | undefined): HomeReads => {
  const lending = useQuery<Lending>({
    ...lendingOptions(owner),
  });
  const instances = useQuery<readonly ComputeInstance[]>({
    ...instancesOptions(owner),
    refetchInterval: (snapshot: QuerySnapshot<readonly ComputeInstance[]>): number | false =>
      refreshWhenActive(hasActiveInstanceOperation(snapshot)),
  });
  const operationList = useQuery<readonly Operation[]>({
    ...operationsOptions(owner),
    refetchInterval: (snapshot: QuerySnapshot<readonly Operation[]>): number | false =>
      refreshWhenActive(hasRunningOperation(snapshot)),
  });
  const keys = useQuery<readonly SshKey[]>({
    ...sshKeysOptions(userId),
    enabled: userId !== undefined,
  });
  return { instances, keys, lending, operations: operationList };
};

const retryReads = async (
  reads: HomeReads,
  me: UseQueryResult<CurrentUser, Error>,
): Promise<void> => {
  await Promise.all([
    reads.lending.refetch(),
    reads.instances.refetch(),
    reads.operations.refetch(),
    reads.keys.refetch(),
    me.refetch(),
  ]);
};

const hasReadError = (reads: HomeReads, me: UseQueryResult<CurrentUser, Error>): boolean =>
  reads.lending.isError ||
  reads.instances.isError ||
  reads.operations.isError ||
  reads.keys.isError ||
  me.isError;

const homeData = (reads: HomeReads): HomeData | undefined => {
  if (
    reads.lending.data === undefined ||
    reads.instances.data === undefined ||
    reads.operations.data === undefined ||
    reads.keys.data === undefined
  ) {
    return undefined;
  }
  return {
    instances: reads.instances.data,
    keys: reads.keys.data,
    lending: reads.lending.data,
    operations: reads.operations.data,
  };
};

const doneFrom = (state: unknown): DoneKind => {
  if (typeof state !== "object" || state === null || !("done" in state)) {
    return "none";
  }
  const value: unknown = state.done;
  if (value === "created" || value === "published" || value === "failed") {
    return value;
  }
  return "none";
};

interface HomeRenderState {
  readonly ownerLabel: string | undefined;
  readonly reads: HomeReads;
  readonly me: UseQueryResult<CurrentUser, Error>;
  readonly now: Date;
  readonly routeState: unknown;
}

const renderHome = ({ ownerLabel, reads, me, now, routeState }: HomeRenderState): ReactElement => {
  if (hasReadError(reads, me)) {
    const onRetry = async (): Promise<void> => retryReads(reads, me);
    return (
      <BorrowerHomePresentational
        feedback={
          <ApiReadFeedback
            errors={[
              reads.lending.error,
              reads.instances.error,
              reads.operations.error,
              reads.keys.error,
              me.error,
            ]}
            title="ホームの情報を取得できませんでした。"
            onRetry={onRetry}
          />
        }
        ownerLabel={ownerLabel}
        state="failed"
      />
    );
  }

  const data = homeData(reads);
  if (data === undefined || me.data === undefined) {
    return <BorrowerHomePresentational ownerLabel={ownerLabel} state="loading" />;
  }
  return (
    <BorrowerHomePresentational
      done={doneFrom(routeState)}
      expiry={borrowerHomeExpiry(data.lending, now)}
      instances={data.instances}
      lending={data.lending}
      next={borrowerHomeNextAction({
        hasInstances: data.instances.length > 0,
        hasKeys: data.keys.length > 0,
        operations: data.operations,
      })}
      now={now}
      operations={data.operations}
      ownerLabel={ownerLabel}
      state="ready"
    />
  );
};

export const BorrowerHomeContainer = (): ReactElement => {
  const { owner, ownerLabel } = useOwnedConsoleScope();
  const me = useMe();
  const reads = useHomeReads(owner, me.data?.id);
  const location = useLocation();
  const now = useNow();
  return renderHome({ ownerLabel, reads, me, now, routeState: location.state });
};
