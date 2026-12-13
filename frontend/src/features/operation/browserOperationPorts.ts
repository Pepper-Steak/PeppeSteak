import type { PollingSignal } from "../../api/operation.ts";
import { wait } from "../../lib/wait.ts";
import type { GenerateIdempotencyKey } from "./operation.ts";

interface PollingClock {
  readonly now: () => number;
  readonly wait: (milliseconds: number, signal?: PollingSignal) => Promise<void>;
}

export const generateIdempotencyKey: GenerateIdempotencyKey = () => globalThis.crypto.randomUUID();

export const browserPollingClock: PollingClock = {
  now: () => globalThis.performance.now(),
  wait,
};

export type { PollingClock };
