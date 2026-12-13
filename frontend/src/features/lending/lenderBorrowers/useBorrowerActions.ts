import { ApiQueryError, isRetryableApiFailure } from "../../../api/apiErrors.ts";
import type { ApiFailure } from "../../../api/client.ts";
import { type LendingAction, lenderBorrowerApi, lendingKeys } from "../../../api/lending.ts";
import type { PollingResult } from "../../operation/public.ts";
import {
  generateIdempotencyKey,
  pollOperation,
  prepareOperationSubmission,
  useOperationMutation,
} from "../../operation/public.ts";

interface Actions {
  readonly failure: ApiFailure | undefined;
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

const actionFailure = (
  error: Error | null,
  result: PollingResult | undefined,
): ApiFailure | undefined => {
  if (error instanceof ApiQueryError) {
    return error.failure;
  }
  if (result?.kind === "unavailable") {
    return result.error;
  }
  return undefined;
};

const useBorrowerActions = (id: string): Actions => {
  const mutation = useOperationMutation(pollOperation, {
    affectedKeys: [lendingKeys.adminList, lendingKeys.adminDetail(id)],
  });
  const start = (action: LendingAction): void => {
    mutation.mutate({
      submit: prepareOperationSubmission(generateIdempotencyKey, (key) =>
        lenderBorrowerApi.act(action, key),
      ),
    });
  };
  const retry = (): void => {
    if (mutation.variables !== undefined) {
      mutation.mutate(mutation.variables);
    }
  };
  const check = (): void => {
    if (mutation.data !== undefined) {
      mutation.mutate({ operation: mutation.data.operation });
    }
  };
  const status = pollingStatus(mutation.data, check);
  const failure = actionFailure(mutation.error, mutation.data);
  return {
    failure,
    busy: mutation.isPending,
    check: status.check,
    message: mutation.error?.message ?? status.message,
    retry: retryIfNeeded(canRetry(mutation.error), retry),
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
