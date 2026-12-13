import type { QueryKey } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { unwrapApiResult } from "../../../api/apiErrors.ts";
import { instancesKey } from "../../../api/compute.ts";
import { lendingKey } from "../../../api/lending.ts";
import { operationsKey } from "../../../api/operation.ts";
import { isDefinitiveApiRejection } from "../../../app/errors/apiErrors.ts";
import { browserCopyText as clipboard } from "../../../lib/browserCopyText.ts";
import type { CopyTextPort } from "../../../lib/copyText.ts";
import type { BorrowerOwner } from "../../identity/public.ts";
import type {
  Operation,
  OperationReads,
  PollingResult,
  SubmitOperation,
} from "../../operation/public.ts";
import { operations, pollOperation, useOperationPolling } from "../../operation/public.ts";
import type { CopyFeedback, RetryFailure } from "./operationListTypes.ts";

interface OperationControls {
  readonly retryingId: string | undefined;
  readonly retryError: RetryFailure | undefined;
  readonly copyFeedback: CopyFeedback | undefined;
  readonly onRetry: (operation: Operation) => Promise<void>;
  readonly onCopy: (operation: Operation) => Promise<void>;
}

const refreshIntervalMs = 3000;
const pollTimeoutMs = 120_000;
type RetryResultMessage =
  | "操作の進み具合を取得できませんでした。再試行してください。"
  | "再試行した操作が完了しませんでした。操作履歴を確認してください。"
  | undefined;

interface OperationControlState {
  readonly retryingId: string | undefined;
  readonly setRetryingId: (value: string | undefined) => void;
  readonly retryError: RetryFailure | undefined;
  readonly setRetryError: (value: RetryFailure | undefined) => void;
  readonly copyFeedback: CopyFeedback | undefined;
  readonly setCopyFeedback: (value: CopyFeedback | undefined) => void;
  readonly retryCommandsRef: { current: Map<string, SubmitOperation> };
  readonly isRetryingRef: { current: boolean };
}

const retryAffectedKeys = (owner: BorrowerOwner | undefined): readonly QueryKey[] => {
  if (owner === undefined) {
    return [];
  }
  return [operationsKey(owner), instancesKey(owner), lendingKey(owner)];
};

const retryResultMessage = (result: PollingResult): RetryResultMessage => {
  if (result.kind === "unavailable") {
    return "操作の進み具合を取得できませんでした。再試行してください。";
  }
  if (result.kind === "finished" && result.operation.status !== "succeeded") {
    return "再試行した操作が完了しませんでした。操作履歴を確認してください。";
  }
  return undefined;
};

const errorMessage = (error: unknown, fallback: string): string => {
  if (error instanceof Error) {
    return error.message;
  }
  return fallback;
};

const useOperationControlState = (): OperationControlState => {
  const [retryingId, setRetryingId] = useState<string | undefined>(undefined);
  const [retryError, setRetryError] = useState<RetryFailure | undefined>(undefined);
  const [copyFeedback, setCopyFeedback] = useState<CopyFeedback | undefined>(undefined);
  const retryCommandsRef = useRef<Map<string, SubmitOperation>>(new Map());
  const isRetryingRef = useRef<boolean>(false);
  return {
    copyFeedback,
    isRetryingRef,
    retryCommandsRef,
    retryError,
    retryingId,
    setCopyFeedback,
    setRetryError,
    setRetryingId,
  };
};

const canBeginRetry = (operation: Operation, state: OperationControlState): boolean => {
  if (state.isRetryingRef.current) {
    return false;
  }
  state.isRetryingRef.current = true;
  state.setRetryingId(operation.id);
  state.setRetryError(undefined);
  return true;
};

const finishRetry = (state: OperationControlState): void => {
  state.isRetryingRef.current = false;
  state.setRetryingId(undefined);
};

const retryCommandFor = (
  operation: Operation,
  operationApi: OperationReads,
  state: OperationControlState,
): SubmitOperation => {
  const existing = state.retryCommandsRef.current.get(operation.id);
  if (existing !== undefined) {
    return existing;
  }
  const command = operationApi.retry(operation.id);
  state.retryCommandsRef.current.set(operation.id, command);
  return command;
};

const submitAndPollRetry = async (
  command: SubmitOperation,
  owner: BorrowerOwner | undefined,
  poll: ReturnType<typeof useOperationPolling>,
  onRejected: (error: unknown) => void,
): Promise<PollingResult> => {
  let accepted: Operation;
  try {
    accepted = unwrapApiResult(await command());
  } catch (error) {
    onRejected(error);
    throw error;
  }
  return poll(
    accepted,
    { intervalMs: refreshIntervalMs, timeoutMs: pollTimeoutMs },
    retryAffectedKeys(owner),
  );
};

const recordRetryResult = (
  operation: Operation,
  result: PollingResult,
  state: OperationControlState,
): void => {
  if (result.kind === "finished") {
    state.retryCommandsRef.current.delete(operation.id);
  }
  const message = retryResultMessage(result);
  if (message !== undefined) {
    state.setRetryError({ message, operationId: operation.id });
  }
};

const discardRetryCommandAfterRejection = (
  operation: Operation,
  error: unknown,
  state: OperationControlState,
): void => {
  if (isDefinitiveApiRejection(error)) {
    state.retryCommandsRef.current.delete(operation.id);
  }
};

const retryOperation = async (options: {
  readonly operation: Operation;
  readonly owner: BorrowerOwner | undefined;
  readonly operations: OperationReads;
  readonly poll: ReturnType<typeof useOperationPolling>;
  readonly state: OperationControlState;
}): Promise<void> => {
  const { operation, owner, operations: operationApi, poll, state } = options;
  if (!canBeginRetry(operation, state)) {
    return;
  }
  try {
    const command = retryCommandFor(operation, operationApi, state);
    const onRejected = (error: unknown): void =>
      discardRetryCommandAfterRejection(operation, error, state);
    const result = await submitAndPollRetry(command, owner, poll, onRejected);
    recordRetryResult(operation, result, state);
  } catch (error) {
    state.setRetryError({
      message: errorMessage(error, "操作を再試行できませんでした。"),
      operationId: operation.id,
    });
  } finally {
    finishRetry(state);
  }
};

const copyOperation = async (
  operation: Operation,
  now: Date,
  clipboardApi: CopyTextPort,
  setCopyFeedback: OperationControlState["setCopyFeedback"],
): Promise<void> => {
  setCopyFeedback(undefined);
  try {
    await clipboardApi.copy(
      `画面: ${globalThis.location.href}\n時刻: ${now.toISOString()}\n操作 ID: ${operation.id}\n種類: ${operation.kind}\n状態: ${operation.status}\n失敗箇所: ${operation.failure?.step ?? "なし"}`,
    );
    setCopyFeedback({ message: "相談用の情報をコピーしました。", tone: "success" });
  } catch {
    setCopyFeedback({
      message: "情報をコピーできませんでした。操作 ID を相談先に伝えてください。",
      tone: "error",
    });
  }
};

const useOperationControls = (owner: BorrowerOwner | undefined, now: Date): OperationControls => {
  const poll = useOperationPolling(pollOperation);
  const state = useOperationControlState();
  const onRetry = (operation: Operation): Promise<void> =>
    retryOperation({ operation, owner, operations, poll, state });
  const onCopy = (operation: Operation): Promise<void> =>
    copyOperation(operation, now, clipboard, state.setCopyFeedback);
  return {
    copyFeedback: state.copyFeedback,
    onCopy,
    onRetry,
    retryError: state.retryError,
    retryingId: state.retryingId,
  };
};

export { useOperationControls };
