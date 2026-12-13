import type { HostResources, HostStatus } from "../../api/compute.ts";
import type { LendingStatus } from "../../api/lending.ts";

interface ActionRow {
  readonly id: string;
  readonly summary: string;
  readonly details?: string | undefined;
  readonly target: string;
  readonly detectedAt: Date;
  readonly isAbnormal: boolean;
  readonly destination?: { readonly label: string; readonly to: string } | undefined;
}

type ActionState =
  | { readonly status: "loading" | "empty" }
  | { readonly status: "error"; readonly onRetry: () => void }
  | { readonly status: "ready"; readonly entries: readonly ActionRow[]; readonly count: number };

interface DeadlineRow {
  readonly id: string;
  readonly borrower: string;
  readonly status: LendingStatus;
  readonly expiresAt: Date;
}

interface CapacityRow {
  readonly id: string;
  readonly name: string;
  readonly status: HostStatus;
  readonly capacity: HostResources;
  readonly allocated: HostResources;
}

type OverviewState<T> =
  | { readonly status: "loading" | "empty" }
  | { readonly status: "error"; readonly onRetry: () => void }
  | { readonly status: "ready"; readonly entries: readonly T[] };

// ListState asks for a callback even for variants that never use it.
const ignoreRetry = (): void => undefined;

export {
  type ActionRow,
  type ActionState,
  type CapacityRow,
  type DeadlineRow,
  ignoreRetry,
  type OverviewState,
};
