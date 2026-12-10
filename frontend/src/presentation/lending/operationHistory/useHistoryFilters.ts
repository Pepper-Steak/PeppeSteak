import { useState } from "react";
import type { OperationFilters } from "../../../application/operation/history.ts";
import { operationKind, operationStatus } from "./historyLabels.ts";
import type { HistoryFilters } from "./historyView.ts";

const initialFilters: HistoryFilters = { kind: "", lendingId: "", status: "" };

interface FilterControls {
  readonly input: HistoryFilters;
  readonly filters: OperationFilters;
  readonly onLending: (lendingId: string) => void;
  readonly onKind: (kind: string) => void;
  readonly onStatus: (status: string) => void;
  readonly apply: () => void;
}

const lendingFilter = (lendingId: string): OperationFilters => {
  const trimmed = lendingId.trim();
  if (trimmed.length > 0) {
    return { lendingId: trimmed };
  }
  return {};
};

const parseFilters = (input: HistoryFilters): OperationFilters => {
  const kind = operationKind(input.kind);
  const status = operationStatus(input.status);
  const filters = lendingFilter(input.lendingId);
  if (kind !== undefined) {
    Object.assign(filters, { kind });
  }
  if (status !== undefined) {
    Object.assign(filters, { status });
  }
  return filters;
};

export const useHistoryFilters = (): FilterControls => {
  const [input, setInput] = useState<HistoryFilters>(initialFilters);
  const [filters, setFilters] = useState<OperationFilters>({});
  const apply = (): void => setFilters(parseFilters(input));
  const onLending = (lendingId: string): void => setInput({ ...input, lendingId });
  const onKind = (kind: string): void => setInput({ ...input, kind });
  const onStatus = (status: string): void => setInput({ ...input, status });
  return { apply, filters, input, onKind, onLending, onStatus };
};
