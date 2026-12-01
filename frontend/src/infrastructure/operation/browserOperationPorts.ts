import type { GenerateIdempotencyKey } from "../../application/operation/operation.ts";
import type { PollingClock, PollingSignal } from "../../application/operation/pollOperation.ts";

const wait = (milliseconds: number, signal?: PollingSignal): Promise<void> =>
  new Promise<void>((resolve) => {
    const finish = (): void => {
      globalThis.clearTimeout(timer);
      signal?.removeEventListener("abort", finish);
      resolve();
    };
    const timer = globalThis.setTimeout(finish, milliseconds);
    signal?.addEventListener("abort", finish);
    if (signal?.aborted === true) {
      finish();
    }
  });

export const generateIdempotencyKey: GenerateIdempotencyKey = () => globalThis.crypto.randomUUID();

export const browserPollingClock: PollingClock = {
  now: () => globalThis.performance.now(),
  wait,
};
