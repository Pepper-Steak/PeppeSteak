import type { QueryKey } from "@tanstack/react-query";

type Context = "identity" | "lending" | "compute" | "publication";

export interface QueryOwner {
  readonly kind: "user" | "organization";
  readonly id: string;
}

export const ownerQueryKey = (
  context: Context,
  owner: QueryOwner,
  resource: string,
): readonly [Context, QueryOwner["kind"], string, string] => [
  context,
  owner.kind,
  owner.id,
  resource,
];

export const itemQueryKey = (
  context: Context,
  owner: QueryOwner,
  resource: string,
  id: string,
): readonly [Context, QueryOwner["kind"], string, string, string] => [
  ...ownerQueryKey(context, owner, resource),
  id,
];

export const scopedKey = (
  context: Context,
  owner: QueryOwner | undefined,
  resource: string,
): QueryKey => {
  if (owner === undefined) {
    return [context, "no-owner", resource];
  }
  return ownerQueryKey(context, owner, resource);
};

export const ownerId = (owner: QueryOwner | undefined): string => {
  if (owner === undefined) {
    throw new Error("Owner is required.");
  }
  return owner.id;
};
