export interface BorrowerOwner {
  readonly id: string;
  readonly kind: "user" | "organization";
  readonly displayName: string;
  readonly organizationAdmin: boolean;
}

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
