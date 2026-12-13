export interface HistoryFilters {
  readonly lendingId: string;
  readonly status: string;
  readonly kind: string;
}

export interface HistoryRow {
  readonly id: string;
  readonly title: string;
  readonly lending: string;
  readonly target: string;
  readonly requester: string;
  readonly statusLabel: string;
  readonly statusTone: "ok" | "running" | "warn" | "error" | "off";
  readonly updatedAt: Date;
  readonly failure?: string | undefined;
  readonly onDetail: () => void;
  readonly onRetry?: (() => void) | undefined;
  readonly retryBusy: boolean;
}

export type HistoryList =
  | { readonly status: "loading" }
  | { readonly status: "empty"; readonly isFiltered: boolean }
  | { readonly status: "error"; readonly message: string; readonly onReload: () => void }
  | { readonly status: "ready"; readonly rows: readonly HistoryRow[] };

export type HistoryDetail =
  | { readonly status: "loading" }
  | { readonly status: "error"; readonly message: string }
  | {
      readonly status: "ready";
      readonly id: string;
      readonly identifiers: readonly string[];
      readonly steps: readonly string[];
      readonly failure?: string | undefined;
    };
