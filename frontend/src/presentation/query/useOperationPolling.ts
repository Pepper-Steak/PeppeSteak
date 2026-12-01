import { type QueryKey, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import type { Operation } from "../../application/operation/operation.ts";
import type { PollingOptions, PollingResult } from "../../application/operation/pollOperation.ts";
import { useApiUseCases } from "../app/apiUseCasesContext.ts";

type Controllers = Map<string, AbortController>;
type ViewPollingOptions = Omit<PollingOptions, "signal">;
type RunPolling = (
  operation: Operation,
  options: ViewPollingOptions,
  affectedKeys: readonly QueryKey[],
) => Promise<PollingResult>;

const replaceController = (controllers: Controllers, id: string): AbortController => {
  controllers.get(id)?.abort();
  const controller = new AbortController();
  controllers.set(id, controller);
  return controller;
};

export const useOperationPolling = (): RunPolling => {
  const queryClient = useQueryClient();
  const { pollOperation } = useApiUseCases();
  const controllersRef = useRef<Controllers | undefined>(undefined);

  useEffect(() => {
    const controllers: Controllers = new Map();
    controllersRef.current = controllers;
    return (): void => {
      controllersRef.current = undefined;
      for (const controller of controllers.values()) {
        controller.abort();
      }
    };
  }, []);

  const refreshAfterPolling = async (
    operation: Operation,
    options: ViewPollingOptions,
    affectedKeys: readonly QueryKey[],
    signal: AbortSignal,
  ): Promise<PollingResult> => {
    const result = await pollOperation(operation, { ...options, signal });
    if (result.kind === "finished" && !signal.aborted) {
      await Promise.all(
        affectedKeys.map((queryKey) => queryClient.invalidateQueries({ queryKey })),
      );
    }
    if (signal.aborted) {
      return { kind: "aborted", operation: result.operation };
    }
    return result;
  };

  return async (
    operation: Operation,
    options: ViewPollingOptions,
    affectedKeys: readonly QueryKey[],
  ): Promise<PollingResult> => {
    const controllers = controllersRef.current;
    if (controllers === undefined) {
      return { kind: "aborted", operation };
    }
    const controller = replaceController(controllers, operation.id);
    try {
      return await refreshAfterPolling(operation, options, affectedKeys, controller.signal);
    } finally {
      if (controllers.get(operation.id) === controller) {
        controllers.delete(operation.id);
      }
    }
  };
};
