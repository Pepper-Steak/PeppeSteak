import type { ReactElement } from "react";
import { useNow } from "../../../components/ui/DateTime/useNow.ts";
import { ApiErrorRedirect } from "../../../shell/errors/ApiErrorRedirect.tsx";
import { actionsState, requiresRedirect } from "../lenderOverviewState.ts";
import { useLenderActions } from "../useLenderOverview.ts";
import { LenderActionsPresentational } from "./LenderActionsPresentational.tsx";

const LenderActionsContainer = (): ReactElement => {
  const query = useLenderActions();
  const now = useNow();
  if (requiresRedirect(query.error)) {
    return <ApiErrorRedirect failure={query.error.failure} />;
  }
  return <LenderActionsPresentational now={now} state={actionsState(query)} />;
};

export { LenderActionsContainer };
