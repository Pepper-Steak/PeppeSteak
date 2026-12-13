import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRef } from "react";
import { unwrapApiResult } from "../../../api/apiErrors.ts";
import { adminOperationKey } from "../../../api/operation.ts";
import { isRetryableApiFailure } from "../../../api/readRetryPolicy.ts";
import type { Operation, SubmitOperation } from "../../operation/public.ts";
import { operationHistory, type QueryOwner } from "../../operation/public.ts";

interface RetryInput {
  readonly operation: Operation;
  readonly submit: SubmitOperation;
}

interface RetryControls {
  readonly busy: boolean;
  readonly error: Error | null;
  readonly send: (operation: Operation) => void;
}

/**
 * 通信失敗の後に同じ冪等キーで送り直すための鍵。Operation が更新された後（再び止まった後）は
 * 新しいキーで送らないと、前回の受付がそのまま返り再試行が実行されない。
 */
const retryKey = (operation: Pick<Operation, "id" | "updatedAt">): string =>
  `${operation.id}:${operation.updatedAt}`;

export const useHistoryRetry = (
  owner: QueryOwner,
  listKey: readonly unknown[],
  onDetail: (operationId: string) => void,
): RetryControls => {
  const client = useQueryClient();
  const preparedRef = useRef(new Map<string, SubmitOperation>());
  const inFlightRef = useRef<{ active: boolean }>({ active: false });
  const retry = useMutation({
    mutationFn: async ({ operation, submit }: RetryInput): Promise<Operation> => {
      const result = await submit();
      if (result.kind === "success" || !isRetryableApiFailure(result)) {
        preparedRef.current.delete(retryKey(operation));
      }
      return unwrapApiResult(result);
    },
    onSettled: (): void => {
      inFlightRef.current.active = false;
    },
    onSuccess: async (operation: Operation): Promise<void> => {
      client.setQueryData(adminOperationKey(owner, operation.id), operation);
      onDetail(operation.id);
      await client.invalidateQueries({ queryKey: listKey });
    },
  });

  const send = (operation: Operation): void => {
    if (inFlightRef.current.active) {
      return;
    }
    const key = retryKey(operation);
    const submit = preparedRef.current.get(key) ?? operationHistory.prepareRetry(operation);
    if (submit !== undefined) {
      preparedRef.current.set(key, submit);
      inFlightRef.current.active = true;
      retry.mutate({ operation, submit });
    }
  };
  return { busy: retry.isPending, error: retry.error, send };
};
