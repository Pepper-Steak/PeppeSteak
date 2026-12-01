import type { GenerateIdempotencyKey } from "../../application/operation/operation.ts";
import type { PollingClock } from "../../application/operation/pollOperation.ts";

export const generateIdempotencyKey: GenerateIdempotencyKey = () => globalThis.crypto.randomUUID();

export const browserPollingClock: PollingClock = {
  now: () => globalThis.performance.now(),
  wait: (milliseconds: number): Promise<void> =>
    new Promise<void>((resolve) => {
      globalThis.setTimeout(resolve, milliseconds);
    }),
};
