import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import { type ReactElement, useState } from "react";
import type { BorrowerLending } from "../../../application/lending/lenderBorrowers.ts";
import { ApiErrorRedirect } from "../../api/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../../api/apiErrorRoute.ts";
import { ApiQueryError, unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { BorrowerDetailsContainer } from "./BorrowerDetailsContainer.tsx";
import { listKey } from "./borrowersKeys.ts";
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
  const { lenderBorrowers } = useApiUseCases();
  const now = useNow();
  const [opened, setOpened] = useState<string | undefined>(undefined);
  const query = useQuery({
    queryFn: async () => unwrapApiResult(await lenderBorrowers.list()),
    queryKey: listKey,
  });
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
