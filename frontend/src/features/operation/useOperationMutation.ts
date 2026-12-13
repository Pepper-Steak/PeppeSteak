import { type QueryKey, type UseMutationResult, useMutation } from "@tanstack/react-query";
import { isDefinitiveApiRejection, unwrapApiResult } from "../../api/apiErrors.ts";
import type { Operation, SubmitOperation } from "./operation.ts";
import type { PollingResult, PollOperation } from "./pollOperation.ts";
import { useOperationPolling } from "./useOperationPolling.ts";

type OperationInput = { readonly submit: SubmitOperation } | { readonly operation: Operation };

interface FollowOptions {
  readonly affectedKeys: readonly QueryKey[];
  readonly timeoutMs?: number;
  readonly onProgress?: (operation: Operation) => void;
  readonly onRejected?: () => void;
}

const intervalMs = 1000;
const defaultTimeoutMs = 120_000;

const sendOperation = async (
  submit: SubmitOperation,
  onRejected: FollowOptions["onRejected"],
): Promise<Operation> => {
  try {
    return unwrapApiResult(await submit());
  } catch (error) {
    if (isDefinitiveApiRejection(error)) {
      onRejected?.();
    }
    throw error;
  }
};

const runOperation = async (
  input: OperationInput,
  poll: ReturnType<typeof useOperationPolling>,
  { affectedKeys, timeoutMs = defaultTimeoutMs, onProgress, onRejected }: FollowOptions,
): Promise<PollingResult> => {
  let operation: Operation;
  if ("submit" in input) {
    operation = await sendOperation(input.submit, onRejected);
  } else {
    ({ operation } = input);
  }
  onProgress?.(operation);
  return poll(
    operation,
    { intervalMs, timeoutMs, ...(onProgress && { onProgress }) },
    affectedKeys,
  );
};

const useOperationMutation = (
  poller: PollOperation,
  options: FollowOptions,
): UseMutationResult<PollingResult, Error, OperationInput> => {
  const poll = useOperationPolling(poller);
  return useMutation({
    mutationFn: (input: OperationInput): Promise<PollingResult> =>
      runOperation(input, poll, options),
  });
};

export type { OperationInput };
export { runOperation, useOperationMutation };
