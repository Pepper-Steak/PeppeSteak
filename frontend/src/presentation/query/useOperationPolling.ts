import { type QueryKey, useQueryClient } from "@tanstack/react-query";
import type { Operation } from "../../application/operation/operation.ts";
import type { PollingOptions, PollingResult } from "../../application/operation/pollOperation.ts";
import { useApiUseCases } from "../app/apiUseCasesContext.ts";

export const useOperationPolling = (): ((
  operation: Operation,
  options: PollingOptions,
  affectedKeys: readonly QueryKey[],
) => Promise<PollingResult>) => {
  const queryClient = useQueryClient();
  const { pollOperation } = useApiUseCases();
  return async (
    operation: Operation,
    options: PollingOptions,
    affectedKeys: readonly QueryKey[],
  ): Promise<PollingResult> => {
    const result = await pollOperation(operation, options);
    if (result.kind === "finished") {
      await Promise.all(
        affectedKeys.map((queryKey) => queryClient.invalidateQueries({ queryKey })),
      );
    }
    return result;
  };
};
