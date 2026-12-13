import type { ApiResult } from "../../api/client.ts";
import type {
  Operation as ApiOperation,
  OperationStatus as ApiOperationStatus,
} from "../../api/operation.ts";

export type OperationStatus = ApiOperationStatus;

export type Operation = ApiOperation;

export type SubmitOperation = () => Promise<ApiResult<Operation>>;
export type GenerateIdempotencyKey = () => string;

/** 受け付け済みで、まだ終わっていない操作か。 */
export const isOperationInProgress = ({ status }: Pick<Operation, "status">): boolean =>
  status === "pending" || status === "running";

/** 呼び出し元は照会できる Operation を渡す。認可の最終判定は Backend が行う。 */
export const canRetryOperation = (
  operation: Pick<Operation, "status" | "target">,
  viewerRole: "owner" | "borrower",
): boolean =>
  (operation.status === "failed" || operation.status === "waiting_for_input") &&
  (operation.target.type !== "lending" || viewerRole === "owner");

export const prepareOperationSubmission = (
  generateKey: GenerateIdempotencyKey,
  send: (key: string) => Promise<ApiResult<Operation>>,
): SubmitOperation => {
  const key = generateKey();
  return () => send(key);
};
