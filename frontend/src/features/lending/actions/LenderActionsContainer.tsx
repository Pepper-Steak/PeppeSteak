import type { ReactElement } from "react";
import { ApiErrorRedirect } from "../../../app/errors/ApiErrorRedirect.tsx";
import { useNow } from "../../../components/ui/DateTime/useNow.ts";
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
