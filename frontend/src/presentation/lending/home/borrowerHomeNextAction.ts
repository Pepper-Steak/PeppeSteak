import { canRetryOperation, type Operation } from "../../../application/operation/operation.ts";
import type { NextAction } from "./borrowerHomeTypes.ts";

interface BorrowerHomeNextActionInput {
  readonly operations: readonly Pick<Operation, "status" | "target">[];
  readonly hasInstances: boolean;
  readonly hasKeys: boolean;
}

export const borrowerHomeNextAction = ({
  operations,
  hasInstances,
  hasKeys,
}: BorrowerHomeNextActionInput): NextAction => {
  if (operations.some((operation) => canRetryOperation(operation, "borrower"))) {
    return "retry";
  }
  if (hasInstances) {
    return "publish";
  }
  if (!hasKeys) {
    return "start";
  }
  return "create";
};
