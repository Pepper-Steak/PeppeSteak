import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import { Navigate, useNavigate, useParams } from "react-router";
import type { LendingEndImpact } from "../../../application/lending/lendingEnd.ts";
import { ApiErrorRedirect } from "../../api/ApiErrorRedirect.tsx";
import { type ApiErrorState, apiErrorRoute } from "../../api/apiErrorRoute.ts";
import { ApiQueryError, unwrapApiResult } from "../../api/apiErrors.ts";
import { ApiReadFeedback } from "../../app/ApiReadFeedback.tsx";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { LendingEndPresentational } from "./LendingEndPresentational.tsx";
import { confirmationFacts } from "./lendingEndView.ts";
import { useLendingEndOperation } from "./useLendingEndOperation.ts";

const notFound = 404;
const returnTo = "/lender/borrowers";
const title = "貸出の終了";

const useEndImpact = (lendingId: string): UseQueryResult<LendingEndImpact> => {
  const { lendingEnd } = useApiUseCases();
  return useQuery({
    queryFn: async () => unwrapApiResult(await lendingEnd.impact(lendingId)),
    queryKey: ["lending", "termination-impact", lendingId],
  });
};

interface Props {
  readonly lendingId: string;
  readonly onBack: () => void;
}

const ReadyImpact = ({
  lendingId,
  onBack,
  impact,
}: Props & { readonly impact: LendingEndImpact }): ReactElement => {
  const { busy, confirm, error, failure, progress } = useLendingEndOperation(lendingId);
  if (failure !== undefined && apiErrorRoute(failure, "/") !== undefined) {
    return <ApiErrorRedirect failure={failure} />;
  }
  if (progress !== undefined) {
    return <LendingEndPresentational onBack={onBack} view={progress} />;
  }
  if (impact.status === "terminating" || impact.status === "terminated") {
    return (
      <LendingEndPresentational
        onBack={onBack}
        view={{
          kind: "unavailable",
          message:
            "この貸出は終了処理中か、すでに終了しています。処理履歴で状況を確認してください。",
        }}
      />
    );
  }
  if (error instanceof ApiQueryError && apiErrorRoute(error.failure, "/") !== undefined) {
    return <ApiErrorRedirect failure={error.failure} />;
  }
  return (
    <LendingEndPresentational
      onBack={onBack}
      view={{
        busy,
        error: error?.message,
        facts: confirmationFacts(impact),
        kind: "confirm",
        name: impact.name,
        onConfirm: confirm,
      }}
    />
  );
};

const LoadImpact = ({ lendingId, onBack }: Props): ReactElement => {
  const query = useEndImpact(lendingId);
  if (
    query.error instanceof ApiQueryError &&
    query.error.failure.kind === "problem" &&
    query.error.failure.status === notFound &&
    query.error.failure.code === "lending.not_found"
  ) {
    return (
      <Navigate
        replace={true}
        state={{ back: "borrowers", kind: "notfound" } satisfies ApiErrorState}
        to="/error"
      />
    );
  }
  if (query.error !== null) {
    return (
      <ApiReadFeedback
        error={query.error}
        onRetry={query.refetch}
        title="終了の影響範囲を取得できませんでした。"
      />
    );
  }
  if (query.data === undefined) {
    return <Notice title="終了の影響範囲を確認中" tone="note" />;
  }
  return <ReadyImpact impact={query.data} lendingId={lendingId} onBack={onBack} />;
};

const LendingEndContainer = (): ReactElement => {
  const { lendingId } = useParams();
  const navigate = useNavigate();
  const back = (): void | Promise<void> => navigate(returnTo);
  if (lendingId === undefined) {
    return <Navigate replace={true} to={returnTo} />;
  }
  return (
    <ConsolePagePresentational title={title}>
      <LoadImpact key={lendingId} lendingId={lendingId} onBack={back} />
    </ConsolePagePresentational>
  );
};

export { LendingEndContainer };
