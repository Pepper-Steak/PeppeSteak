import type { CurrentUser } from "../../api/identity.ts";

export type BorrowerOwner = CurrentUser["borrowers"][number];

export const ownerKey = (owner: BorrowerOwner): string => `${owner.kind}:${owner.id}`;

export const selectOwner = (
  choices: readonly BorrowerOwner[],
  selectedKey: string | undefined,
): BorrowerOwner | undefined =>
  choices.find((owner) => ownerKey(owner) === selectedKey) ??
  choices.find((owner) => owner.kind === "user");
