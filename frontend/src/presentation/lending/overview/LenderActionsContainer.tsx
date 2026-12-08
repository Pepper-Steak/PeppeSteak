import type { ReactElement } from "react";
import { ApiErrorRedirect } from "../../api/ApiErrorRedirect.tsx";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { LenderActionsPresentational } from "./LenderActionsPresentational.tsx";
import { actionsState, requiresRedirect } from "./lenderOverviewState.ts";
import { useLenderActions } from "./useLenderOverview.ts";

const LenderActionsContainer = (): ReactElement => {
  const query = useLenderActions();
  const now = useNow();
  if (requiresRedirect(query.error)) {
    return <ApiErrorRedirect failure={query.error.failure} />;
  }
  return <LenderActionsPresentational now={now} state={actionsState(query)} />;
};

export { LenderActionsContainer };
