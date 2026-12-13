import type { ApiFailure, ApiResult } from "../../api/client.ts";
import { browserApiClient } from "../../api/client.ts";
import type {
  GetOperation as ApiGetOperation,
  PollingSignal as ApiPollingSignal,
} from "../../api/operation.ts";
import { createGetOperation } from "../../api/operation.ts";
import { apiReadRetryLimit, isRetryableApiFailure } from "../../api/readRetryPolicy.ts";
import { browserPollingClock, type PollingClock } from "./browserOperationPorts.ts";
import type { Operation } from "./operation.ts";

const isValidDelay = (milliseconds: number): boolean =>
  Number.isFinite(milliseconds) && milliseconds > 0;

/** 待機と照会に必要な中止の契約。ブラウザでは AbortSignal を渡せる。 */
export type PollingSignal = ApiPollingSignal;

export type GetOperation = ApiGetOperation;

export interface PollingOptions {
  readonly intervalMs: number;
  readonly timeoutMs: number;
  readonly onProgress?: (operation: Operation) => void;
  readonly signal?: PollingSignal;
}

export type PollingResult =
  | { readonly kind: "finished" | "timedOut" | "aborted"; readonly operation: Operation }
  | { readonly kind: "unavailable"; readonly operation: Operation; readonly error: ApiFailure };

export type PollOperation = (initial: Operation, options: PollingOptions) => Promise<PollingResult>;

export const createOperationPoller =
  (read: GetOperation, clock: PollingClock): PollOperation =>
  (
    initial: Operation,
    { intervalMs, timeoutMs, onProgress, signal }: PollingOptions,
  ): Promise<PollingResult> => {
    if (!(isValidDelay(intervalMs) && isValidDelay(timeoutMs))) {
      throw new RangeError("Invalid polling interval or timeout.");
    }

    const deadline = clock.now() + timeoutMs;
    const readBeforeDeadline = async (): Promise<ApiResult<Operation> | undefined> => {
      const beforeWait = deadline - clock.now();
      if (beforeWait <= 0) {
        return undefined;
      }
      await clock.wait(Math.min(intervalMs, beforeWait), signal);
      const remaining = deadline - clock.now();
      if (signal?.aborted === true || remaining <= 0) {
        return undefined;
      }
      return read(initial.id, remaining, signal);
    };
    const continueAfterFailure = (
      operation: Operation,
      error: ApiFailure,
      retries: number,
    ): PollingResult | Promise<PollingResult> => {
      if (clock.now() >= deadline) {
        return { kind: "timedOut", operation };
      }
      if (retries < apiReadRetryLimit && isRetryableApiFailure(error)) {
        return poll(operation, retries + 1);
      }
      return { error, kind: "unavailable", operation };
    };
    const continueAfterRead = (
      operation: Operation,
      result: ApiResult<Operation> | undefined,
      retries: number,
    ): PollingResult | Promise<PollingResult> => {
      if (signal?.aborted === true) {
        return { kind: "aborted", operation };
      }
      if (result === undefined) {
        return { kind: "timedOut", operation };
      }
      if (result.kind !== "success") {
        return continueAfterFailure(operation, result, retries);
      }
      onProgress?.(result.data);
      return poll(result.data, 0);
    };
    const poll = async (operation: Operation, retries: number): Promise<PollingResult> => {
      if (signal?.aborted === true) {
        return { kind: "aborted", operation };
      }
      if (operation.status !== "pending" && operation.status !== "running") {
        return { kind: "finished", operation };
      }
      return continueAfterRead(operation, await readBeforeDeadline(), retries);
    };
    return poll(initial, 0);
  };

export const pollOperation = createOperationPoller(
  createGetOperation(browserApiClient),
  browserPollingClock,
);
