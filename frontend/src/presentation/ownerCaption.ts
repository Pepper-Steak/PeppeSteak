import type { BorrowerOwner } from "../application/identity/ownerSelection.ts";

export const ownerCaption = ({
  kind,
  displayName,
}: Pick<BorrowerOwner, "kind" | "displayName">): string => {
  if (kind === "user") {
    return `個人（${displayName}）`;
  }
  return `${displayName}（組織）`;
};

