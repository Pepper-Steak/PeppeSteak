import type { QueryKey } from "@tanstack/react-query";
import { instancesKey } from "../../../api/compute.ts";
import { lendingKey } from "../../../api/lending.ts";
import { operationsKey } from "../../../api/operation.ts";
import type { BorrowerOwner } from "../../identity/public.ts";

export const affectedQueryKeys = (
  owner: BorrowerOwner,
  instanceKey: QueryKey,
  isDeleting: boolean,
): readonly QueryKey[] => {
  const ownerKeys: readonly QueryKey[] = [
    instancesKey(owner),
    operationsKey(owner),
    lendingKey(owner),
  ];
  if (isDeleting) {
    return ownerKeys;
  }
  return [instanceKey, ...ownerKeys];
};
