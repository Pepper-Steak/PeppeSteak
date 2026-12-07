interface CopyFeedback {
  readonly tone: "success" | "error";
  readonly message: string;
}

interface RetryFailure {
  readonly operationId: string;
  readonly message: string;
}

interface OperationListItem {
  readonly id: string;
  readonly kind: string;
  readonly target: { readonly type: "lending" | "instance" | "endpoint"; readonly id: string };
  readonly requestedBy: string | undefined;
  readonly status:
    | "pending"
    | "running"
    | "succeeded"
    | "failed"
    | "waiting_for_input"
    | "canceled";
  readonly steps: readonly {
    readonly name: string;
    readonly status: "pending" | "running" | "succeeded" | "failed";
  }[];
  readonly failure: { readonly step: string; readonly code: string } | undefined;
  readonly createdAt: string;
  readonly canRetry: boolean;
}

export type { CopyFeedback, OperationListItem, RetryFailure };
