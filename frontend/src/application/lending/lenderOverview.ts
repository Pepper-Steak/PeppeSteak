import type { ApiResult } from "../api/ApiResult.ts";
import type { LenderAction } from "../operation/lenderActions.ts";

interface LendingDeadline {
  readonly id: string;
  readonly borrower: string;
  readonly status: "active" | "paused" | "terminated" | "terminating";
  readonly expiresAt: string;
}

interface HostResources {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
}

interface HostCapacity {
  readonly id: string;
  readonly name: string;
  readonly status: "online" | "maintenance" | "unreachable";
  readonly allocated: HostResources;
  readonly capacity: HostResources;
}

interface LenderOverview {
  readonly listActions: () => Promise<ApiResult<readonly LenderAction[]>>;
  readonly listDeadlines: () => Promise<ApiResult<readonly LendingDeadline[]>>;
  readonly listCapacity: () => Promise<ApiResult<readonly HostCapacity[]>>;
}

const nearestDeadlines = (items: readonly LendingDeadline[]): readonly LendingDeadline[] =>
  items
    .filter(({ status }) => status !== "terminated")
    .toSorted((a, b) => Date.parse(a.expiresAt) - Date.parse(b.expiresAt));

export { type HostCapacity, type LenderOverview, type LendingDeadline, nearestDeadlines };
