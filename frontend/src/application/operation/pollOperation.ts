import type { ApiFailure, ApiResult } from "../api/ApiResult.ts";
import type { Operation } from "./operation.ts";

const isValidDelay = (milliseconds: number): boolean =>
  Number.isFinite(milliseconds) && milliseconds > 0;

/** 待機と照会に必要な中止の契約。ブラウザでは AbortSignal を渡せる。 */
export interface PollingSignal {
  readonly aborted: boolean;
  readonly addEventListener: (type: "abort", listener: () => void) => void;
  readonly removeEventListener: (type: "abort", listener: () => void) => void;
}

export type GetOperation = (
  id: string,
  timeoutMs: number,
  signal?: PollingSignal,
) => Promise<ApiResult<Operation>>;

export interface PollingClock {
  readonly now: () => number;
  readonly wait: (milliseconds: number, signal?: PollingSignal) => Promise<void>;
}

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
      await clock.wait(Math.min(intervalMs, Math.max(0, deadline - clock.now())), signal);
      const remaining = deadline - clock.now();
      if (signal?.aborted === true || remaining <= 0) {
        return undefined;
      }
      return read(initial.id, remaining, signal);
    };
    const continueAfterRead = (
      operation: Operation,
      result: ApiResult<Operation> | undefined,
    ): PollingResult | Promise<PollingResult> => {
      if (signal?.aborted === true) {
        return { kind: "aborted", operation };
      }
      if (result === undefined || clock.now() >= deadline) {
        return { kind: "timedOut", operation };
      }
      if (result.kind !== "success") {
        return { error: result, kind: "unavailable", operation };
      }
      onProgress?.(result.data);
      return poll(result.data);
    };
    const poll = async (operation: Operation): Promise<PollingResult> => {
      if (signal?.aborted === true) {
        return { kind: "aborted", operation };
      }
      if (operation.status !== "pending" && operation.status !== "running") {
        return { kind: "finished", operation };
      }
      return continueAfterRead(operation, await readBeforeDeadline());
    };
    return poll(initial);
  };
