import { useMutation } from "@tanstack/react-query";
import { useRef, useState } from "react";
import type { Operation, SubmitOperation } from "../../../application/operation/operation.ts";
import type { PollingResult } from "../../../application/operation/pollOperation.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useOperationPolling } from "../../query/useOperationPolling.ts";
import type { Progress } from "./lendingEndProps.ts";
import { asProgress } from "./lendingEndView.ts";

const intervalMs = 1000;
const timeoutMs = 120_000;

interface EndOperation {
  readonly confirm: () => void;
  readonly busy: boolean;
  readonly error: Error | null;
  readonly progress: Progress | undefined;
}

const useEndProgress = (
  lendingId: string,
): {
  readonly begin: (operation: Operation) => Promise<void>;
  readonly progress: Progress | undefined;
} => {
  const poll = useOperationPolling();
  const [operation, setOperation] = useState<Operation>();
  const [result, setResult] = useState<PollingResult>();
  const begin = async (initial: Operation): Promise<void> => {
    setResult(undefined);
    setOperation(initial);
    const polled = await poll(initial, { intervalMs, onProgress: setOperation, timeoutMs }, [
      ["lending", "termination-impact", lendingId],
      ["lending", "admin-lendings"],
    ]);
    if (polled.kind !== "aborted") {
      setOperation(polled.operation);
      setResult(polled);
    }
  };
  if (operation === undefined) {
    return { begin, progress: undefined };
  }
  const resume = (): void => {
    begin(operation).catch(() => setResult({ kind: "timedOut", operation }));
  };
  return { begin, progress: asProgress(operation, result, resume) };
};

const useLendingEndOperation = (lendingId: string): EndOperation => {
  const { lendingEnd } = useApiUseCases();
  const { begin, progress } = useEndProgress(lendingId);
  const submitRef = useRef<SubmitOperation | undefined>(undefined);
  const { isPending, error, mutate } = useMutation({
    mutationFn: async (): Promise<Operation> => {
      submitRef.current ??= lendingEnd.prepare(lendingId);
      return unwrapApiResult(await submitRef.current());
    },
    onSuccess: begin,
  });
  const confirm = (): void => {
    if (!isPending) {
      mutate();
    }
  };
  return { busy: isPending, confirm, error, progress };
};

export { useLendingEndOperation };
