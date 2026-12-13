import { useOutletContext } from "react-router";
import type { CurrentUser } from "../../api/identity.ts";

type BorrowerOwner = CurrentUser["borrowers"][number];

interface ConsoleScope {
  readonly owner: BorrowerOwner | undefined;
  readonly ownerLabel: string | undefined;
}

interface OwnedConsoleScope extends ConsoleScope {
  readonly owner: BorrowerOwner;
}

export const useConsoleScope = (): ConsoleScope => useOutletContext<ConsoleScope>();

/** BorrowerOwnerLayout は持ち主がいるときにだけ画面を描く。 */
export const useOwnedConsoleScope = (): OwnedConsoleScope => useOutletContext<OwnedConsoleScope>();

export type { ConsoleScope };
