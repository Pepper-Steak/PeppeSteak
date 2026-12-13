import {
  type QueryKey,
  type UseQueryResult,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import type { ReactElement } from "react";
import { operationsOptions } from "../../../api/operation.ts";
import { useNow } from "../../../components/ui/DateTime/useNow.ts";
import { ApiReadFeedback } from "../../../shell/errors/ApiReadFeedback.tsx";
import { useOwnedConsoleScope } from "../../../shell/layouts/consoleScope.ts";
import type { CurrentUser } from "../../identity/public.ts";
import { type BorrowerOwner, useMe } from "../../identity/public.ts";
import { canRetryOperation, type Operation } from "../../operation/public.ts";
import { OperationListPresentational } from "./OperationListPresentational.tsx";
import { useOperationControls } from "./operationListControls.ts";
import type { OperationListItem } from "./operationListTypes.ts";

const refreshIntervalMs = 3000;
type RefreshSchedule = typeof refreshIntervalMs | false;

interface QuerySnapshot<Data> {
  readonly state: { readonly data: Data | undefined };
}

interface OperationReads {
  readonly operations: UseQueryResult<readonly Operation[], Error>;
  readonly operationQueryKey: QueryKey;
}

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

const useOperationReads = (owner: BorrowerOwner): OperationReads => {
  const options = operationsOptions(owner);
  const { queryKey } = options;
  const operationQuery = useQuery<readonly Operation[]>({
    ...options,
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
  readonly owner: BorrowerOwner;
  readonly ownerLabel: string | undefined;
  readonly me: UseQueryResult<CurrentUser, Error>;
  readonly reads: OperationReads;
  readonly now: Date;
  readonly controls: ReturnType<typeof useOperationControls>;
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
      feedback={
        <ApiReadFeedback
          errors={[reads.operations.error, me.error]}
          title="操作履歴を取得できませんでした。"
          onRetry={onRetry}
        />
      }
      ownerLabel={ownerLabel}
      state="error"
    />
  );
};

const renderReadyOperationList = (props: OperationListContentProps): ReactElement => {
  const { controls, reads, now, ownerLabel, me, client } = props;
  const operations = (reads.operations.data ?? []).map(
    (operation): OperationListItem => ({
      id: operation.id,
      kind: operation.kind,
      target: operation.target,
      requestedBy: operation.requestedBy,
      status: operation.status,
      steps: operation.steps,
      failure: operation.failure,
      createdAt: operation.createdAt,
      canRetry: canRetryOperation(operation, "borrower"),
    }),
  );
  const findOperation = (operationId: string): Operation | undefined =>
    reads.operations.data?.find((operation) => operation.id === operationId);
  const onRetry = async (operationId: string): Promise<void> => {
    const operation = findOperation(operationId);
    if (operation !== undefined) {
      await controls.onRetry(operation);
    }
  };
  const onCopy = async (operationId: string): Promise<void> => {
    const operation = findOperation(operationId);
    if (operation !== undefined) {
      await controls.onCopy(operation);
    }
  };
  const onReload = async (): Promise<void> => {
    await client.invalidateQueries({ queryKey: reads.operationQueryKey });
  };
  return (
    <OperationListPresentational
      copyFeedback={controls.copyFeedback}
      now={now}
      onCopy={onCopy}
      onReload={onReload}
      onRetry={onRetry}
      operations={operations}
      ownerLabel={ownerLabel}
      retryError={controls.retryError}
      retryingId={controls.retryingId}
      state="ready"
      viewerId={me.data?.id ?? ""}
    />
  );
};

const OperationListContent = (props: OperationListContentProps): ReactElement => {
  const { ownerLabel, reads, me } = props;
  if (reads.operations.isError || me.isError) {
    return renderOperationListError(ownerLabel, reads, me);
  }

  if (reads.operations.data === undefined || me.data === undefined) {
    return <OperationListPresentational ownerLabel={ownerLabel} state="loading" />;
  }
  return renderReadyOperationList(props);
};

export const OperationListContainer = (): ReactElement => {
  const { owner, ownerLabel } = useOwnedConsoleScope();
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
