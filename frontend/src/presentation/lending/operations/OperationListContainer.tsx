import {
  type QueryKey,
  type UseQueryResult,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import type { ReactElement } from "react";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type { CurrentUser } from "../../../application/identity/session.ts";
import type { Operation } from "../../../application/operation/operation.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useConsoleScope } from "../../app/consoleScope.ts";
import { useMe } from "../../identity/useMe.ts";
import { ownerQueryKey } from "../../query/queryKeys.ts";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { OperationListPresentational } from "./OperationListPresentational.tsx";
import { useOperationControls } from "./operationListControls.ts";
import type { OperationControls } from "./operationListTypes.ts";

const refreshIntervalMs = 3000;
type RefreshSchedule = typeof refreshIntervalMs | false;
const noOwnerOperationsKey: QueryKey = ["lending", "no-owner", "operations"];

interface QuerySnapshot<Data> {
  readonly state: { readonly data: Data | undefined };
}

interface OperationReads {
  readonly operations: UseQueryResult<readonly Operation[], Error>;
  readonly operationQueryKey: QueryKey;
}

const ownerId = (owner: BorrowerOwner | undefined): string => {
  if (owner === undefined) {
    throw new Error("表示できる持ち主がありません。");
  }
  return owner.id;
};

const operationsKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerOperationsKey;
  }
  return ownerQueryKey("lending", owner, "operations");
};

const hasRunningOperations = ({ state }: QuerySnapshot<readonly Operation[]>): boolean =>
  state.data?.some(
    (operation: Operation) => operation.status === "pending" || operation.status === "running",
  ) === true;

const refreshWhileRunning = (snapshot: QuerySnapshot<readonly Operation[]>): RefreshSchedule => {
  if (hasRunningOperations(snapshot)) {
    return refreshIntervalMs;
  }
  return false;
};

const useOperationReads = (owner: BorrowerOwner | undefined): OperationReads => {
  const { operations } = useApiUseCases();
  const queryKey = operationsKey(owner);
  const operationQuery = useQuery<readonly Operation[]>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<readonly Operation[]> =>
      unwrapApiResult(await operations.list(ownerId(owner))),
    queryKey,
    refetchInterval: refreshWhileRunning,
  });
  return { operationQueryKey: queryKey, operations: operationQuery };
};

const retryQuery = async (
  query: UseQueryResult<readonly Operation[], Error>,
  me: UseQueryResult<CurrentUser, Error>,
): Promise<void> => {
  await Promise.all([query.refetch(), me.refetch()]);
};

interface OperationListContentProps {
  readonly owner: BorrowerOwner | undefined;
  readonly ownerLabel: string | undefined;
  readonly me: UseQueryResult<CurrentUser, Error>;
  readonly reads: OperationReads;
  readonly now: Date;
  readonly controls: OperationControls;
  readonly client: ReturnType<typeof useQueryClient>;
}

const renderOperationListError = (
  ownerLabel: string | undefined,
  reads: OperationReads,
  me: UseQueryResult<CurrentUser, Error>,
): ReactElement => {
  const onRetry = async (): Promise<void> => retryQuery(reads.operations, me);
  return (
    <OperationListPresentational
      message="操作履歴を取得できませんでした。"
      onRetry={onRetry}
      ownerLabel={ownerLabel}
      state="error"
    />
  );
};

const renderReadyOperationList = (props: OperationListContentProps): ReactElement => {
  const { controls, reads, now, ownerLabel, me, client } = props;
  const onReload = async (): Promise<void> => {
    await client.invalidateQueries({ queryKey: reads.operationQueryKey });
  };
  return (
    <OperationListPresentational
      copyFeedback={controls.copyFeedback}
      now={now}
      onCopy={controls.onCopy}
      onReload={onReload}
      onRetry={controls.onRetry}
      operations={reads.operations.data ?? []}
      ownerLabel={ownerLabel}
      retryError={controls.retryError}
      retryingId={controls.retryingId}
      state="ready"
      viewerId={me.data?.id ?? ""}
    />
  );
};

const OperationListContent = (props: OperationListContentProps): ReactElement => {
  const { owner, ownerLabel, reads, me } = props;
  if (owner === undefined) {
    return <OperationListPresentational ownerLabel={ownerLabel} state="no-owner" />;
  }
  if (reads.operations.isError || me.isError) {
    return renderOperationListError(ownerLabel, reads, me);
  }
  if (reads.operations.data === undefined || me.data === undefined) {
    return <OperationListPresentational ownerLabel={ownerLabel} state="loading" />;
  }
  return renderReadyOperationList(props);
};

export const OperationListContainer = (): ReactElement => {
  const { owner, ownerLabel } = useConsoleScope();
  const me = useMe();
  const reads = useOperationReads(owner);
  const now = useNow();
  const controls = useOperationControls(owner, now);
  const client = useQueryClient();
  return (
    <OperationListContent
      client={client}
      controls={controls}
      me={me}
      now={now}
      owner={owner}
      ownerLabel={ownerLabel}
      reads={reads}
    />
  );
};
