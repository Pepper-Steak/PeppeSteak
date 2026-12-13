import type { UseQueryResult } from "@tanstack/react-query";
import { type ReactElement, useState } from "react";
import { ApiQueryError } from "../../../api/apiErrors.ts";
import { useNow } from "../../../components/ui/DateTime/useNow.ts";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { ApiErrorRedirect } from "../../../shell/errors/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../../../shell/errors/apiErrorRoute.ts";
import type { BorrowerLending } from "../lenderBorrowers.ts";
import { useNamedLendings } from "../useNamedLendings.ts";
import { BorrowerDetailsContainer } from "./BorrowerDetailsContainer.tsx";
import { asRow } from "./borrowersProjection.ts";
import type { List } from "./borrowersProps.ts";
import { LenderBorrowersPresentational } from "./LenderBorrowersPresentational.tsx";

const asList = (
  query: UseQueryResult<readonly BorrowerLending[]>,
  onOpen: (id: string) => void,
): List => {
  if (query.error !== null) {
    return { kind: "error", message: query.error.message, onRetry: query.refetch };
  }
  if (query.data === undefined) {
    return { kind: "loading" };
  }
  if (query.data.length === 0) {
    return { kind: "empty" };
  }
  return { kind: "ready", onOpen, rows: query.data.map(asRow) };
};

const LenderBorrowersContainer = (): ReactElement => {
  const now = useNow();
  const [opened, setOpened] = useState<string | undefined>(undefined);
  const query = useNamedLendings();
  if (
    query.error instanceof ApiQueryError &&
    apiErrorRoute(query.error.failure, "/") !== undefined
  ) {
    return <ApiErrorRedirect failure={query.error.failure} />;
  }
  return (
    <ConsolePagePresentational title="借り手">
      <LenderBorrowersPresentational list={asList(query, setOpened)} now={now} />
      {opened !== undefined && <BorrowerDetailsContainer id={opened} key={opened} />}
    </ConsolePagePresentational>
  );
};

export { LenderBorrowersContainer };
