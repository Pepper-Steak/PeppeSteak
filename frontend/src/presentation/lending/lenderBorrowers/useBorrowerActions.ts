import { type UseMutationResult, useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { isRetryableApiFailure } from "../../../application/api/readRetryPolicy.ts";
import type { LendingAction } from "../../../application/lending/lenderBorrowers.ts";
import type { Operation, SubmitOperation } from "../../../application/operation/operation.ts";
import type { PollingResult } from "../../../application/operation/pollOperation.ts";
import { ApiQueryError, unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useOperationPolling } from "../../query/useOperationPolling.ts";
import { detailKey, listKey } from "./borrowersKeys.ts";

const intervalMs = 1000;
const timeoutMs = 120_000;
interface Actions {
  readonly busy: boolean;
  readonly message: string | undefined;
  readonly start: (action: LendingAction) => void;
  readonly retry: (() => void) | undefined;
  readonly check: (() => void) | undefined;
}

const messages: Readonly<Record<"unknown" | "done" | "failed", string>> = {
  done: "操作が完了しました。",
  failed: "操作が完了しませんでした。処理履歴を確認してください。",
  unknown: "依頼は受け付け済みですが、結果を確認できませんでした。",
};

const actionMessage = (state: PollingResult): string => {
  if (state.kind !== "finished") {
    return messages.unknown;
  }
  if (state.operation.status === "succeeded") {
    return messages.done;
  }
  return messages.failed;
};

const useFollowAction = (id: string): UseMutationResult<PollingResult, Error, Operation> => {
  const poll = useOperationPolling();
  return useMutation({
    mutationFn: (operation: Operation): Promise<PollingResult> =>
      poll(operation, { intervalMs, timeoutMs }, [listKey, detailKey(id)]),
  });
};

const canRetry = (error: Error | null): boolean =>
  error instanceof ApiQueryError && isRetryableApiFailure(error.failure);

const pollingStatus = (
  state: PollingResult | undefined,
  check: () => void,
): Pick<Actions, "message" | "check"> => {
  if (state === undefined || state.kind === "aborted") {
    return { check: undefined, message: undefined };
  }
  if (state.kind !== "finished") {
    return { check, message: actionMessage(state) };
  }
  return { check: undefined, message: actionMessage(state) };
};

const useBorrowerActions = (id: string): Actions => {
  const { lenderBorrowers } = useApiUseCases();
  const follow = useFollowAction(id);
  const [last, setLast] = useState<{ readonly submit: SubmitOperation }>();
  const sent = useMutation({
    mutationFn: async (submit: SubmitOperation): Promise<Operation> =>
      unwrapApiResult(await submit()),
    onSuccess: (operation: Operation): void => follow.mutate(operation),
  });
  const start = (action: LendingAction): void => {
    follow.reset();
    const submit = lenderBorrowers.prepare(action);
    setLast({ submit });
    sent.mutate(submit);
  };
  const retry = (): void => {
    if (last !== undefined) {
      sent.mutate(last.submit);
    }
  };
  const check = (): void => {
    if (follow.data !== undefined) {
      follow.mutate(follow.data.operation);
    }
  };
  const status = pollingStatus(follow.data, check);
  return {
    busy: sent.isPending || follow.isPending,
    check: status.check,
    message: sent.error?.message ?? status.message,
    retry: retryIfNeeded(canRetry(sent.error), retry),
    start,
  };
};

const retryIfNeeded = (isRetryable: boolean, retry: () => void): (() => void) | undefined => {
  if (isRetryable) {
    return retry;
  }
  return undefined;
};

export { useBorrowerActions };
