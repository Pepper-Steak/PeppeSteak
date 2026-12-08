import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRef } from "react";
import type { Operation, SubmitOperation } from "../../../application/operation/operation.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { itemQueryKey, type QueryOwner } from "../../query/queryKeys.ts";

interface RetryInput {
  readonly operation: Operation;
  readonly submit: SubmitOperation;
}

interface RetryControls {
  readonly busy: boolean;
  readonly error: Error | null;
  readonly send: (operation: Operation) => void;
}

export const useHistoryRetry = (
  owner: QueryOwner,
  listKey: readonly unknown[],
  onDetail: (operationId: string) => void,
): RetryControls => {
  const { operationHistory } = useApiUseCases();
  const client = useQueryClient();
  const preparedRef = useRef(new Map<string, SubmitOperation>());
  const inFlightRef = useRef(false);
  const retry = useMutation({
    mutationFn: async ({ operation, submit }: RetryInput): Promise<Operation> => {
      const result = await submit();
      if (result.kind !== "network") {
        preparedRef.current.delete(operation.id);
      }
      return unwrapApiResult(result);
    },
    onSettled: (): void => {
      inFlightRef.current = false;
    },
    onSuccess: async (operation: Operation): Promise<void> => {
      client.setQueryData(
        itemQueryKey("lending", owner, "admin-operation", operation.id),
        operation,
      );
      onDetail(operation.id);
      await client.invalidateQueries({ queryKey: listKey });
    },
  });

  const send = (operation: Operation): void => {
    if (inFlightRef.current) {
      return;
    }
    const submit =
      preparedRef.current.get(operation.id) ?? operationHistory.prepareRetry(operation);
    if (submit !== undefined) {
      preparedRef.current.set(operation.id, submit);
      inFlightRef.current = true;
      retry.mutate({ operation, submit });
    }
  };
  return { busy: retry.isPending, error: retry.error, send };
};
