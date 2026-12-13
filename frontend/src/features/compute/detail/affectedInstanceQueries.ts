import type { QueryKey } from "@tanstack/react-query";
import { computeKeys } from "../../../api/compute.ts";
import { lendingKeys } from "../../../api/lending.ts";
import { operationKeys } from "../../../api/operation.ts";
import type { BorrowerOwner } from "../../identity/public.ts";

export const affectedQueryKeys = (
  owner: BorrowerOwner,
  instanceKey: QueryKey,
  isDeleting: boolean,
): readonly QueryKey[] => {
  const ownerKeys: readonly QueryKey[] = [
    computeKeys.instances(owner),
    operationKeys.borrower(owner),
    lendingKeys.borrower(owner),
  ];
  if (isDeleting) {
    return ownerKeys;
  }
  return [instanceKey, ...ownerKeys];
};
