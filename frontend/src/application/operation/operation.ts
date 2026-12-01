import type { ApiResult } from "../api/ApiResult.ts";

export type OperationStatus =
  | "pending"
  | "running"
  | "succeeded"
  | "failed"
  | "waiting_for_input"
  | "canceled";

export interface Operation {
  readonly id: string;
  readonly kind: string;
  readonly target: { readonly type: "lending" | "instance" | "endpoint"; readonly id: string };
  readonly borrower: { readonly kind: "user" | "organization"; readonly id: string };
  readonly lendingId: string;
  readonly requestedBy: string | undefined;
  readonly status: OperationStatus;
  readonly steps: readonly {
    readonly name: string;
    readonly status: "pending" | "running" | "succeeded" | "failed";
  }[];
  readonly failure: { readonly step: string; readonly code: string } | undefined;
  readonly canRetry: boolean;
  readonly createdAt: string;
  readonly updatedAt: string;
}

export type SubmitOperation = () => Promise<ApiResult<Operation>>;
export type GenerateIdempotencyKey = () => string;

export const prepareOperationSubmission = (
  generateKey: GenerateIdempotencyKey,
  send: (key: string) => Promise<ApiResult<Operation>>,
): SubmitOperation => {
  const key = generateKey();
  return () => send(key);
};
