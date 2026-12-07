import type { CurrentUser } from "./session.ts";

export type BorrowerOwner = CurrentUser["borrowers"][number];

export const requireOwnerId = (owner: BorrowerOwner | undefined): string => {
  if (owner === undefined) {
    // biome-ignore lint/security/noSecrets: 固定の画面案内文であり、秘密情報ではない。
    throw new Error("表示できる持ち主がありません。");
  }
  return owner.id;
};

export const ownerKey = (owner: BorrowerOwner): string => `${owner.kind}:${owner.id}`;

export const selectOwner = (
  choices: readonly BorrowerOwner[],
  selectedKey: string | undefined,
): BorrowerOwner | undefined =>
  choices.find((owner) => ownerKey(owner) === selectedKey) ??
  choices.find((owner) => owner.kind === "user");
