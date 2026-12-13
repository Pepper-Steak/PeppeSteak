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
  readonly status: "active" | "paused" | "terminated" | "terminating";
  readonly expiresAt: Date;
}

interface ResourceRow {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
}

interface CapacityRow {
  readonly id: string;
  readonly name: string;
  readonly status: "online" | "maintenance" | "unreachable";
  readonly capacity: ResourceRow;
  readonly allocated: ResourceRow;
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
