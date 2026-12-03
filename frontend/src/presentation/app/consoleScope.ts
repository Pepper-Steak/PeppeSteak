import { useOutletContext } from "react-router";
import type { BorrowerOwner } from "../../application/identity/ownerSelection.ts";

export interface ConsoleScope {
  readonly owner: BorrowerOwner | undefined;
  readonly ownerLabel: string | undefined;
}

export const useConsoleScope = (): ConsoleScope => useOutletContext<ConsoleScope>();
