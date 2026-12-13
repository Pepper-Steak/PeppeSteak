import type { Operation } from "../../operation/public.ts";

interface CopyFeedback {
  readonly tone: "success" | "error";
  readonly message: string;
}

interface RetryFailure {
  readonly operationId: string;
  readonly message: string;
}

/** 一覧の 1 行。Operation の表示に使う項目と、再試行できるかを持つ。 */
type OperationListItem = Pick<
  Operation,
  "id" | "kind" | "target" | "requestedBy" | "status" | "steps" | "failure" | "createdAt"
> & { readonly canRetry: boolean };

export type { CopyFeedback, OperationListItem, RetryFailure };
