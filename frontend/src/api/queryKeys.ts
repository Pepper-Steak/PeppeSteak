type Context = "identity" | "lending" | "compute" | "publication" | "operation";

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
