import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import { type ReactElement, useState } from "react";
import type { OperationFilters } from "../../../application/operation/history.ts";
import { canRetryOperation, type Operation } from "../../../application/operation/operation.ts";
import { ApiErrorRedirect } from "../../api/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../../api/apiErrorRoute.ts";
import { ApiQueryError, problemMessage, unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useMe } from "../../identity/useMe.ts";
import { itemQueryKey, ownerQueryKey } from "../../query/queryKeys.ts";
import { useNow } from "../../ui/DateTime/useNow.ts";
import {
  kindLabel,
  kindOptions,
  statusLabel,
  statusOptions,
  stepStatusLabel,
} from "./historyLabels.ts";
import type { HistoryDetail, HistoryList, HistoryRow } from "./historyView.ts";
import { OperationHistoryPresentational } from "./OperationHistoryPresentational.tsx";
import { useHistoryFilters } from "./useHistoryFilters.ts";
import { type HistoryNames, useHistoryNames } from "./useHistoryNames.ts";
import { useHistoryRetry } from "./useHistoryRetry.ts";

const failureText = (operation: Operation): string | undefined => {
  if (operation.failure !== undefined) {
    return `${operation.failure.step}: ${problemMessage(operation.failure.code)}`;
  }
  return undefined;
};

const identifiers = (operation: Operation): readonly string[] => {
  const entries = [
    `処理 ID: ${operation.id}`,
    `貸出 ID: ${operation.lendingId}`,
    `対象 ID: ${operation.target.id}`,
  ];
  if (operation.requestedBy !== undefined) {
    entries.push(`依頼者 ID: ${operation.requestedBy}`);
  }
  return entries;
};

const detailView = (
  selected: string | undefined,
  data: Operation | undefined,
  error: Error | null,
): HistoryDetail | undefined => {
  if (selected === undefined) {
    return undefined;
  }
  if (error !== null) {
    return { message: error.message, status: "error" };
  }
  if (data === undefined) {
    return { status: "loading" };
  }
  return {
    failure: failureText(data),
    id: data.id,
    identifiers: identifiers(data),
    status: "ready",
    steps: data.steps.map(({ name, status }) => `${name}: ${stepStatusLabel(status)}`),
  };
};

const listView = (
  query: UseQueryResult<readonly Operation[]>,
  row: (item: Operation) => HistoryRow,
  isFiltered: boolean,
): HistoryList => {
  if (query.error !== null) {
    const onReload = async (): Promise<void> => {
      await query.refetch();
    };
    return { message: query.error.message, onReload, status: "error" };
  }
  if (query.data === undefined) {
    return { status: "loading" };
  }
  if (query.data.length === 0) {
    return { isFiltered, status: "empty" };
  }
  return { rows: query.data.map(row), status: "ready" };
};

const rowOf = (
  operation: Operation,
  select: (id: string) => void,
  retry: ReturnType<typeof useHistoryRetry>,
  names: HistoryNames,
): HistoryRow => {
  const status = statusLabel(operation.status);
  const onDetail = (): void => select(operation.id);
  let onRetry: (() => void) | undefined;
  if (canRetryOperation(operation, "owner")) {
    onRetry = (): void => retry.send(operation);
  }
  return {
    failure: failureText(operation),
    id: operation.id,
    lending: names.lending(operation),
    onDetail,
    onRetry,
    requester: names.requester(operation),
    retryBusy: retry.busy,
    statusLabel: status.label,
    statusTone: status.tone,
    target: names.target(operation),
    title: kindLabel(operation.kind),
    updatedAt: new Date(operation.updatedAt),
  };
};

interface HistoryQueries {
  readonly query: UseQueryResult<readonly Operation[]>;
  readonly detail: UseQueryResult<Operation>;
  readonly retry: ReturnType<typeof useHistoryRetry>;
}

const useHistoryQueries = (
  filters: OperationFilters,
  selected: string | undefined,
  setSelected: (id: string) => void,
): HistoryQueries => {
  const { operationHistory } = useApiUseCases();
  const { data: me } = useMe();
  const owner = { id: me?.id ?? "", kind: "user" } as const;
  const isOwner = me?.role === "owner";
  const listKey = ownerQueryKey("lending", owner, "admin-operations");
  const query = useQuery({
    enabled: isOwner,
    queryFn: async () => unwrapApiResult(await operationHistory.list(filters)),
    queryKey: [...listKey, filters],
  });
  const detail = useQuery({
    enabled: selected !== undefined && isOwner,
    queryFn: async () => unwrapApiResult(await operationHistory.get(selected ?? "")),
    queryKey: itemQueryKey("lending", owner, "admin-operation", selected ?? ""),
  });
  const retry = useHistoryRetry(owner, listKey, setSelected);
  return { detail, query, retry };
};

const findAuthFailure = (errors: readonly (Error | null)[]): ApiQueryError | undefined =>
  errors.find(
    (error): error is ApiQueryError =>
      error instanceof ApiQueryError && apiErrorRoute(error.failure, "/") !== undefined,
  );

export const OperationHistoryContainer = (): ReactElement => {
  const { apply, filters, input, onKind, onLending, onStatus } = useHistoryFilters();
  const [selected, setSelected] = useState<string>();
  const now = useNow();
  const { detail, query, retry } = useHistoryQueries(filters, selected, setSelected);
  const names = useHistoryNames(query.data ?? []);
  const authFailure = findAuthFailure([query.error, detail.error, retry.error]);
  if (authFailure !== undefined) {
    return <ApiErrorRedirect failure={authFailure.failure} />;
  }
  const submit = (): void => {
    setSelected(undefined);
    apply();
  };
  return (
    <OperationHistoryPresentational
      detail={detailView(selected, detail.data, detail.error)}
      filters={input}
      kindOptions={kindOptions}
      lendingOptions={names.lendingOptions}
      list={listView(
        query,
        (operation: Operation): HistoryRow => rowOf(operation, setSelected, retry, names),
        Object.keys(filters).length > 0,
      )}
      now={now}
      onFilter={submit}
      onKind={onKind}
      onLending={onLending}
      onStatus={onStatus}
      retryMessage={retry.error?.message}
      statusOptions={statusOptions}
    />
  );
};
