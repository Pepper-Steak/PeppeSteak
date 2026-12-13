import type { ComputeInstance } from "../../api/compute.ts";

/** 処理中の操作がある VM を含むか。含む間は一覧を取り直して進み具合を出す。 */
const hasActiveInstanceOperation = (instances: readonly ComputeInstance[]): boolean =>
  instances.some((instance) => instance.activeOperationId !== undefined);

export { hasActiveInstanceOperation };
