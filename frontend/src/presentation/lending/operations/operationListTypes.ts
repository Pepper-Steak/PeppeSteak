import type { Operation } from "../../../application/operation/operation.ts";

interface CopyFeedback {
  readonly tone: "success" | "error";
  readonly message: string;
}

interface RetryFailure {
  readonly operationId: string;
  readonly message: string;
}

interface OperationControls {
  readonly retryingId: string | undefined;
  readonly retryError: RetryFailure | undefined;
  readonly copyFeedback: CopyFeedback | undefined;
  readonly onRetry: (operation: Operation) => Promise<void>;
  readonly onCopy: (operation: Operation) => Promise<void>;
}

export type { CopyFeedback, OperationControls, RetryFailure };
