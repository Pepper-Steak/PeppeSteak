import type { BorrowerOwner as ApiBorrowerOwner } from "../../api/identity.ts";
export type BorrowerOwner = ApiBorrowerOwner;

export const ownerChoices = (
  viewerId: string,
  borrowers: readonly BorrowerOwner[],
): readonly BorrowerOwner[] => {
  const organizations = new Map<string, BorrowerOwner>();
  for (const borrower of borrowers) {
    if (borrower.kind === "organization") {
      organizations.set(borrower.id, borrower);
    }
  }
  const personal = borrowers.find(
    (borrower) => borrower.kind === "user" && borrower.id === viewerId,
  );
  if (personal === undefined) {
    return [...organizations.values()];
  }
  return [personal, ...organizations.values()];
};
