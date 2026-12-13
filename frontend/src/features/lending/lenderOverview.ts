import type {
  HostCapacity as ApiHostCapacity,
  LendingDeadline as ApiLendingDeadline,
} from "../../api/lending.ts";

type LendingDeadline = ApiLendingDeadline;

type HostCapacity = ApiHostCapacity;

const nearestDeadlines = (items: readonly LendingDeadline[]): readonly LendingDeadline[] =>
  items
    .filter(({ status }) => status !== "terminated")
    .toSorted((a, b) => Date.parse(a.expiresAt) - Date.parse(b.expiresAt));

export { type HostCapacity, type LendingDeadline, nearestDeadlines };
