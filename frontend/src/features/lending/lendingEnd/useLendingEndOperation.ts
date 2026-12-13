import { useRef, useState } from "react";
import type { ApiFailure } from "../../../api/client.ts";
import { endLending, lendingKeys } from "../../../api/lending.ts";
import type {
  Operation,
  OperationInput,
  PollingResult,
  SubmitOperation,
} from "../../operation/public.ts";
import {
  generateIdempotencyKey,
  pollOperation,
  prepareOperationSubmission,
  useOperationMutation,
} from "../../operation/public.ts";
import type { Progress } from "./lendingEndProps.ts";
import { asProgress } from "./lendingEndView.ts";

interface EndOperation {
  readonly confirm: () => void;
  readonly busy: boolean;
  readonly error: Error | null;
  readonly progress: Progress | undefined;
  readonly failure: ApiFailure | undefined;
}

const pollingFailure = (result: PollingResult | undefined): ApiFailure | undefined => {
  if (result?.kind === "unavailable") {
    return result.error;
  }
  return undefined;
};

const useEndProgress = (
  onRejected: () => void,
): {
  readonly begin: (input: OperationInput) => void;
  readonly error: Error | null;
  readonly busy: boolean;
  readonly progress: Progress | undefined;
  readonly failure: ApiFailure | undefined;
} => {
  const [operation, setOperation] = useState<Operation | undefined>(undefined);
  const mutation = useOperationMutation(pollOperation, {
    affectedKeys: [lendingKeys.adminList],
    onProgress: setOperation,
    onRejected,
  });
  const begin = (input: OperationInput): void => mutation.mutate(input);
  const result = mutation.data;
  const current = result?.operation ?? operation;
  const resume = (): void => {
    if (current !== undefined) {
      begin({ operation: current });
    }
  };
  const state = {
    begin,
    busy: mutation.isPending,
    error: mutation.error,
    failure: pollingFailure(result),
  };
  if (current === undefined) {
    return { ...state, progress: undefined };
  }
  return { ...state, progress: asProgress(current, result, resume) };
};

const useLendingEndOperation = (lendingId: string): EndOperation => {
  const submitRef = useRef<SubmitOperation | undefined>(undefined);
  const clearSubmit = (): void => {
    submitRef.current = undefined;
  };
  const { begin, busy, error, progress, failure } = useEndProgress(clearSubmit);
  const confirm = (): void => {
    if (!busy) {
      const submit =
        submitRef.current ??
        prepareOperationSubmission(generateIdempotencyKey, (key) => endLending(lendingId, key));
      submitRef.current = submit;
      begin({ submit });
    }
  };
  return { busy, confirm, error, failure, progress };
};

export { useLendingEndOperation };
