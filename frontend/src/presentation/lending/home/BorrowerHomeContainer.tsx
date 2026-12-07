import { type QueryKey, type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import { useLocation } from "react-router";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type { CurrentUser } from "../../../application/identity/session.ts";
import type { SshKey } from "../../../application/identity/sshKeys.ts";
import type {
  ConsoleLending,
  NoConsoleLending,
} from "../../../application/lending/consoleReads.ts";
import type { Operation } from "../../../application/operation/operation.ts";
import type { ComputeInstance } from "../../../domain/compute/instance.ts";
import { type ExpiryStage, expiryStage } from "../../../domain/lending/expiryStage.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useConsoleScope } from "../../app/consoleScope.ts";
import { useMe } from "../../identity/useMe.ts";
import { ownerQueryKey } from "../../query/queryKeys.ts";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { BorrowerHomePresentational } from "./BorrowerHomePresentational.tsx";

const refreshIntervalMs = 3000;
type RefreshSchedule = typeof refreshIntervalMs | false;
const noOwnerLendingKey: QueryKey = ["lending", "no-owner", "home"];
const noOwnerInstancesKey: QueryKey = ["compute", "no-owner", "instances"];
const noOwnerOperationsKey: QueryKey = ["lending", "no-owner", "operations"];
const noUserKeysKey: QueryKey = ["identity", "ssh-keys", "no-user"];

type Lending = ConsoleLending | NoConsoleLending;
type DoneKind = "none" | "created" | "published" | "failed";
type NextAction = "start" | "create" | "publish" | "retry";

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

const getOwnerId = (owner: BorrowerOwner | undefined): string => {
  if (owner === undefined) {
    throw new Error("表示できる持ち主がありません。");
  }
  return owner.id;
};

const lendingQueryKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerLendingKey;
  }
  return ownerQueryKey("lending", owner, "home");
};

const instancesQueryKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerInstancesKey;
  }
  return ownerQueryKey("compute", owner, "instances");
};

const operationsQueryKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerOperationsKey;
  }
  return ownerQueryKey("lending", owner, "operations");
};

const keysQueryKey = (userId: string | undefined): QueryKey => {
  if (userId === undefined) {
    return noUserKeysKey;
  }
  return ["identity", "ssh-keys", userId];
};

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

const useHomeReads = (owner: BorrowerOwner | undefined, userId: string | undefined): HomeReads => {
  const { consoleReads, compute, operations, sshKeys } = useApiUseCases();
  const lending = useQuery<Lending>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<Lending> =>
      unwrapApiResult(await consoleReads.getLending(getOwnerId(owner))),
    queryKey: lendingQueryKey(owner),
  });
  const instances = useQuery<readonly ComputeInstance[]>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<readonly ComputeInstance[]> =>
      unwrapApiResult(await compute.listInstances(getOwnerId(owner))),
    queryKey: instancesQueryKey(owner),
    refetchInterval: (snapshot: QuerySnapshot<readonly ComputeInstance[]>): number | false =>
      refreshWhenActive(hasActiveInstanceOperation(snapshot)),
  });
  const operationList = useQuery<readonly Operation[]>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<readonly Operation[]> =>
      unwrapApiResult(await operations.list(getOwnerId(owner))),
    queryKey: operationsQueryKey(owner),
    refetchInterval: (snapshot: QuerySnapshot<readonly Operation[]>): number | false =>
      refreshWhenActive(hasRunningOperation(snapshot)),
  });
  const keys = useQuery<readonly SshKey[]>({
    enabled: userId !== undefined,
    queryFn: async (): Promise<readonly SshKey[]> => unwrapApiResult(await sshKeys.list()),
    queryKey: keysQueryKey(userId),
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

const nextAction = (data: HomeData): NextAction => {
  const hasFailedOperation = data.operations.some(
    (operation: Operation) =>
      operation.status === "failed" || operation.status === "waiting_for_input",
  );
  if (hasFailedOperation) {
    return "retry";
  }
  if (data.instances.length > 0) {
    return "publish";
  }
  if (data.keys.length === 0) {
    return "start";
  }
  return "create";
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

const expiryFor = (lending: Lending, now: Date): ExpiryStage | undefined => {
  if (lending.kind === "none") {
    return undefined;
  }
  return expiryStage(lending.expiresAt, now);
};

interface HomeRenderState {
  readonly owner: BorrowerOwner | undefined;
  readonly ownerLabel: string | undefined;
  readonly reads: HomeReads;
  readonly me: UseQueryResult<CurrentUser, Error>;
  readonly now: Date;
  readonly routeState: unknown;
}

const renderHome = ({
  owner,
  ownerLabel,
  reads,
  me,
  now,
  routeState,
}: HomeRenderState): ReactElement => {
  if (owner === undefined) {
    return <BorrowerHomePresentational ownerLabel={ownerLabel} state="no-owner" />;
  }
  if (hasReadError(reads, me)) {
    const onRetry = async (): Promise<void> => retryReads(reads, me);
    return (
      <BorrowerHomePresentational
        message="ホームの情報を取得できませんでした。"
        onRetry={onRetry}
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
      expiry={expiryFor(data.lending, now)}
      instances={data.instances}
      lending={data.lending}
      next={nextAction(data)}
      now={now}
      operations={data.operations}
      ownerLabel={ownerLabel}
      state="ready"
    />
  );
};

export const BorrowerHomeContainer = (): ReactElement => {
  const { owner, ownerLabel } = useConsoleScope();
  const me = useMe();
  const reads = useHomeReads(owner, me.data?.id);
  const location = useLocation();
  const now = useNow();
  return renderHome({ owner, ownerLabel, reads, me, now, routeState: location.state });
};
